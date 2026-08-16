package service

import (
	"path/filepath"
	"testing"

	"bookkeeping-cli/internal/store"
)

func TestSummaryAndCategoryStatsUseCorrectSigns(t *testing.T) {
	dataStore := store.New(filepath.Join(t.TempDir(), "ledger.json"))
	ledger := New(dataStore)

	if _, err := ledger.Add("100.00", "工资", "2026-08-01", "八月工资"); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Add("-20.00", "餐饮", "2026-08-16", "午饭"); err != nil {
		t.Fatal(err)
	}

	summary, err := ledger.Summary("2026-08")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Income.String() != "100.00" || summary.Expense.String() != "20.00" || summary.Balance.String() != "80.00" {
		t.Fatalf("unexpected summary: %#v", summary)
	}

	stats, err := ledger.CategoryStats("2026-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 || stats[0].Category != "工资" || stats[0].Net.String() != "100.00" {
		t.Fatalf("unexpected category stats: %#v", stats)
	}
}
