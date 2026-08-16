package service

import (
	"path/filepath"
	"testing"

	"bookkeeping-cli/internal/store"
)

func TestListFilterDoesNotCorruptLedgerCache(t *testing.T) {
	dataStore := store.New(filepath.Join(t.TempDir(), "ledger.json"))
	ledger := New(dataStore)

	if _, err := ledger.Add("500.00", "工资", "2026-07-31", "七月工资"); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Add("-20.00", "餐饮", "2026-08-16", "午饭"); err != nil {
		t.Fatal(err)
	}

	if _, err := ledger.List(ListOptions{Month: "2026-08"}); err != nil {
		t.Fatal(err)
	}

	stats, err := ledger.CategoryStats("")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected two categories after filtered list, got %d: %#v", len(stats), stats)
	}
}
