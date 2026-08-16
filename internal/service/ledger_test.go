package service

import (
	"path/filepath"
	"testing"

	"bookkeeping-cli/internal/store"
)

func TestLedgerAddSummaryCategoryDelete(t *testing.T) {
	dataStore := store.New(filepath.Join(t.TempDir(), "ledger.json"))
	ledger := New(dataStore)

	income, err := ledger.Add("100.00", "工资", "2026-08-01", "八月工资")
	if err != nil {
		t.Fatal(err)
	}
	expense, err := ledger.Add("-38.50", "餐饮", "2026-08-16", "午饭")
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledger.Add("-20.00", "交通", "2026-07-31", "上月")
	if err != nil {
		t.Fatal(err)
	}

	summary, err := ledger.Summary("2026-08")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Income.String() != "100.00" || summary.Expense.String() != "38.50" || summary.Balance.String() != "61.50" {
		t.Fatalf("unexpected summary: %#v", summary)
	}

	stats, err := ledger.CategoryStats("2026-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(stats))
	}

	if _, err := ledger.Delete(expense.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Delete(expense.ID); err == nil {
		t.Fatal("expected delete missing entry to fail")
	}
	if _, err := ledger.Delete("   "); err == nil {
		t.Fatal("expected empty id to fail")
	}

	list, err := ledger.List(ListOptions{Month: "2026-08"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != income.ID {
		t.Fatalf("unexpected list after delete: %#v", list)
	}
}
