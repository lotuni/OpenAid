package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

func TestLegacySnapshotDropsSettlementIdentifiersOnStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	legacy := `{"Mode":"mock","Allocations":[
		{"grant_id":"grant_legacy","status":"expired","amount":"25.00","Results":{
			"create":{"Status":"succeeded","Escrow":{"Owner":"legacy-owner","Sequence":42},"TxHash":"legacy-create"},
			"refund":{"Status":"succeeded","Escrow":{"Owner":"legacy-owner","Sequence":42},"TxHash":"legacy-refund"}
		}}
	]}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	api, err := NewDemo(time.Now, path)
	if err != nil {
		t.Fatal(err)
	}
	a := api.data.Allocations[0]
	if a.ID != "grant_legacy" || usesBudget(a) || a.Results[settlement.Create].Status != settlement.Succeeded ||
		a.Results[settlement.Refund].Status != settlement.Succeeded {
		t.Fatalf("migration changed grant state: %+v", a)
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"TxHash"`, `"Escrow"`, "legacy-create", "legacy-refund", "legacy-owner"} {
		if strings.Contains(string(payload), field) {
			t.Fatalf("migrated snapshot retained %s: %s", field, payload)
		}
	}
}
