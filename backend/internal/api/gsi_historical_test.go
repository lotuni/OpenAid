package api

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/japanese"
)

func TestReviewedArakawaArchiveEvidence(t *testing.T) {
	page, err := url.Parse(arakawa2019Page)
	if err != nil {
		t.Fatal(err)
	}
	eventPage := fmt.Sprintf(`<h1>令和元年東日本台風に関する情報</h1><div>
<a href="%s">浸水推定段彩図の浸水範囲の輪郭線（GeoJSON、シェープファイル）</a>
（久慈川、荒川水系（入間川・越辺川・都幾川））
<a href="https://maps.gsi.go.jp/#14/35.964808/139.455686/&amp;lcd=%s">地理院地図による閲覧</a></div>`,
		arakawa2019ZIP, arakawa2019Tile)
	tilePage := fmt.Sprintf(`<h4 id="t%s">令和元年台風第19号 浸水推定段彩図 荒川水系（入間川・越辺川・都幾川）</h4>
<table><tr><td>備考</td><td>10月14日16時時点で国土地理院が収集した情報</td></tr></table>`, arakawa2019Tile)
	catalog := gsiCatalog{client: &http.Client{Transport: gsiTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != gsiTileCatalog {
			t.Fatalf("unexpected metadata URL: %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tilePage))}, nil
	})}}
	match, err := catalog.historicalArakawaMap(context.Background(), page, []byte(eventPage))
	if err != nil || match.archiveMember != arakawa2019Member || match.observedAt.IsZero() {
		t.Fatalf("missing reviewed map: %+v, %v", match, err)
	}
	unlinked := strings.Replace(eventPage, arakawa2019Tile, "different_layer", 1)
	if candidate, err := catalog.historicalArakawaMap(context.Background(), page, []byte(unlinked)); err != nil || candidate.download != "" {
		t.Fatalf("an unlinked official layer must not match: %+v, %v", candidate, err)
	}
	tilePage = strings.Replace(tilePage, "16時", "17時", 1)
	if candidate, err := catalog.historicalArakawaMap(context.Background(), page, []byte(eventPage)); err != nil || candidate.download != "" {
		t.Fatalf("changed reference time must remain pending: %+v, %v", candidate, err)
	}

	d := disaster{
		ID: "2019-flood", EventID: arakawa2019Evidence.forecastArea, Name: arakawa2019Evidence.floodTitle,
		ObservedAt: arakawa2019Evidence.firstReportAt, FloodConfirmedThrough: arakawa2019Evidence.lastReportAt,
	}
	if gsiDateMatches(match.observedAt, d) || findGSIMap(d, []disaster{d}, []gsiMap{match}).download == "" {
		t.Fatal("reviewed evidence should be required for the later reference time")
	}
	other := d
	other.ID = "another-flood"
	other.ObservedAt = d.ObservedAt.Add(-time.Hour)
	if findGSIMap(other, []disaster{other}, []gsiMap{match}).download != "" ||
		findGSIMap(d, []disaster{d, other}, []gsiMap{match}).download != "" {
		t.Fatal("the evidence must not match a different or competing flood")
	}
}

func TestReviewedArakawaZIPRequiresUniqueUnchangedMember(t *testing.T) {
	reader, err := gzip.NewReader(bytes.NewReader(arakawaInundationGzip))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	reviewed, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		alternate string
		contents  []byte
		wantError string
	}{
		{"exact member", "別の河川.geojson", reviewed, ""},
		{"duplicate member", arakawa2019Member, reviewed, "more than one matching"},
		{"different contents", "別の河川.geojson", []byte(`{"type":"FeatureCollection"}`), "differs from the reviewed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var archive bytes.Buffer
			z := zip.NewWriter(&archive)
			for i, name := range []string{arakawa2019Member, tc.alternate} {
				encoded, err := japanese.ShiftJIS.NewEncoder().String(name)
				if err != nil {
					t.Fatal(err)
				}
				entry, err := z.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("folder%d/%s", i, encoded), NonUTF8: true, Method: zip.Deflate})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := entry.Write(tc.contents); err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			catalog := gsiCatalog{client: &http.Client{Transport: gsiTransport(func(req *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(archive.Bytes()))}, nil
			})}}
			result, err := catalog.downloadArea(context.Background(), gsiMap{
				download: arakawa2019ZIP, archiveMember: arakawa2019Member, archiveSHA256: arakawa2019SHA256,
			})
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("expected %q, got %v", tc.wantError, err)
				}
			} else if err != nil || len(result) != 668 {
				t.Fatalf("expected the Arakawa geometry, got %d features: %v", len(result), err)
			}
		})
	}
}
