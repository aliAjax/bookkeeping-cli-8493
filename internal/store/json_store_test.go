package store

import (
	"os"
	"path/filepath"
	"testing"

	"bookkeeping-cli/internal/model"
	"bookkeeping-cli/pkg/money"
)

func TestJSONStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "ledger.json")
	dataStore := New(path)

	amount, _ := money.Parse("88.50")
	entry := model.Entry{
		ID:       "e-test",
		Amount:   amount,
		Category: "交通",
		Date:     "2026-08-16",
		Note:     "地铁",
	}
	if err := dataStore.Save([]model.Entry{entry}); err != nil {
		t.Fatal(err)
	}
	loaded, err := dataStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].ID != entry.ID || loaded[0].Amount != entry.Amount {
		t.Fatalf("unexpected loaded data: %#v", loaded)
	}
}

func TestJSONStoreMissingFile(t *testing.T) {
	dataStore := New(filepath.Join(t.TempDir(), "missing.json"))
	loaded, err := dataStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 0 {
		t.Fatalf("expected empty ledger, got %#v", loaded)
	}
}

func TestJSONStoreRejectsMalformedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := os.WriteFile(path, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New(path).Load(); err == nil {
		t.Fatal("expected malformed file error")
	}
}
