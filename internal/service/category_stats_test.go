package service

import (
	"path/filepath"
	"testing"

	"bookkeeping-cli/internal/store"
)

func TestCategoryStatsBuildsIndexForAllEntries(t *testing.T) {
	dataStore := store.New(filepath.Join(t.TempDir(), "ledger.json"))
	ledger := New(dataStore)

	if _, err := ledger.Add("100.00", "工资", "2026-08-01", "八月工资"); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Add("-20.00", "餐饮", "2026-08-16", "午饭"); err != nil {
		t.Fatal(err)
	}

	stats, err := ledger.CategoryStats("")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected two categories, got %d: %#v", len(stats), stats)
	}
}
