package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/api"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/residents"
	"github.com/labstack/echo/v4"
)

//go:embed iruma-2019-bulletins.zip
var irumaFloodBulletins []byte

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	profiles, err := residents.LoadFromEnvironment(ctx)
	if err != nil {
		return err
	}
	backend, err := api.NewDemo(time.Now, "", profiles)
	if err != nil {
		return err
	}
	server := echo.New()
	backend.Register(server)

	fmt.Println("2019年の気象庁洪水電文を再生し、国土地理院の公開データを取得します。")
	count, err := backend.ReplayFloodArchive(ctx, irumaFloodBulletins)
	if err != nil {
		return fmt.Errorf("洪水オラクルの再生に失敗しました: %w", err)
	}
	if count != 15 {
		return fmt.Errorf("再生した電文は %d 件です。期待値は15件です", count)
	}
	disasters, err := get[struct {
		Items []struct {
			ID             string `json:"id"`
			Name           string `json:"name"`
			Status         string `json:"assessment_status"`
			InundationFile string `json:"inundation_archive_member"`
			InundationURL  string `json:"inundation_download"`
		} `json:"items"`
	}](ctx, server, "/disasters", "")
	if err != nil {
		return err
	}
	if len(disasters.Items) != 1 {
		return fmt.Errorf("検知した災害は %d 件です。期待値は1件です", len(disasters.Items))
	}
	d := disasters.Items[0]
	fmt.Printf("電文 %d 件 → %s (%s)\n", count, d.Name, d.Status)
	if d.Status != "assessed" || d.InundationFile == "" || d.InundationURL == "" {
		return fmt.Errorf("災害 %s の公開GeoJSONを自動照合できず、給付判定を保留しました", d.ID)
	}
	fmt.Printf("自動照合したGeoJSONは %s です。\n", d.InundationFile)

	// The first pass submits the mock escrow and the second confirms it.
	for range 2 {
		if err := backend.Reconcile(ctx); err != nil {
			return fmt.Errorf("モック決済の照合に失敗しました: %w", err)
		}
	}
	type grantList struct {
		Items []api.Grant `json:"items"`
	}
	a, err := get[grantList](ctx, server, "/me/grants", "demo-resident-a")
	if err != nil {
		return err
	}
	b, err := get[grantList](ctx, server, "/me/grants", "demo-resident-b")
	if err != nil {
		return err
	}
	if len(a.Items) != 1 || len(b.Items) != 0 {
		return fmt.Errorf("給付枠の件数は住民Aが%d件、住民Bが%d件です。期待値はAが1件、Bが0件です", len(a.Items), len(b.Items))
	}
	grant := a.Items[0]
	if grant.ProjectID != "project_"+d.ID || grant.Amount != "25.00" || grant.Status != "claimable" {
		return fmt.Errorf("住民Aの給付枠が期待値と異なります（プロジェクト %s、金額 %s、状態 %s）",
			grant.ProjectID, grant.Amount, grant.Status)
	}
	donation, err := get[struct {
		EligibleNumber int `json:"eligible_number"`
		DonatedNumber  int `json:"donated_number"`
	}](ctx, server, "/donations/"+url.PathEscape(grant.DonationID), "demo-municipality")
	if err != nil {
		return err
	}
	if donation.EligibleNumber != 1 || donation.DonatedNumber != 1 {
		return fmt.Errorf("緊急支援の対象は%d件、資金拘束が確定した給付枠は%d件です。期待値はどちらも1件です",
			donation.EligibleNumber, donation.DonatedNumber)
	}
	fmt.Printf("住民Aは1件、%s RLUSDを受取可能 (%s)\n", grant.Amount, grant.Status)
	fmt.Println("住民Bは0件")
	return nil
}

func get[T any](ctx context.Context, handler http.Handler, path, token string) (T, error) {
	var result T
	request := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		return result, fmt.Errorf("GET %s: HTTP %d: %s", path, response.Code, response.Body)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		return result, fmt.Errorf("decode GET %s: %w", path, err)
	}
	return result, nil
}
