package service

import (
	"path/filepath"
	"sync"
	"testing"

	"bookkeeping-cli/internal/store"
)

func TestConcurrentAddHasNoDataRace(t *testing.T) {
	dataStore := store.New(filepath.Join(t.TempDir(), "ledger.json"))
	ledger := New(dataStore)

	const count = 20
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, err := ledger.Add("1.00", "餐饮", "2026-08-16", "并发记账"); err != nil {
				t.Errorf("add %d: %v", n, err)
			}
		}(i)
	}
	wg.Wait()

	if got := ledger.metrics.addCount(); got != count {
		t.Fatalf("expected %d recorded adds, got %d", count, got)
	}
}
