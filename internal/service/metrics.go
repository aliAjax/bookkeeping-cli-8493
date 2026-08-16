package service

import "sync/atomic"

// metrics holds counters that may be updated by concurrent goroutines.
// The fields are accessed outside the LedgerService mutex (recordAdd is
// called before Lock in Add), so they must be concurrency-safe on their own.
type metrics struct {
	adds atomic.Int64
}

func newMetrics() metrics {
	return metrics{}
}

func (m *metrics) recordAdd() {
	m.adds.Add(1)
}

func (m *metrics) addCount() int {
	return int(m.adds.Load())
}
