package store

import (
	"path/filepath"
	"testing"

	"bookkeeping-cli/internal/model"
	"bookkeeping-cli/pkg/money"
)

func TestAtomicSavePreservesLatestEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	dataStore := New(path)

	first, _ := money.Parse("10.00")
	if err := dataStore.Save([]model.Entry{{ID: "e-old", Amount: first, Category: "餐饮", Date: "2026-08-01"}}); err != nil {
		t.Fatal(err)
	}

	second, _ := money.Parse("-20.00")
	if err := dataStore.Save([]model.Entry{{ID: "e-new", Amount: second, Category: "交通", Date: "2026-08-16"}}); err != nil {
		t.Fatal(err)
	}

	loaded, err := dataStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].ID != "e-new" {
		t.Fatalf("expected latest entry after atomic save, got %#v", loaded)
	}
}
