package service

import "sync"

// metrics 是 LedgerService 的运行指标。它必须能被多个 goroutine 安全更新，
// 因此每次读写都要经过同一个互斥锁，避免 Add 并发调用时丢失计数或触发 data race。
type metrics struct {
	mu sync.Mutex

	adds    int
	deletes int
	lists   int
	loads   int
	saves   int
}

func newMetrics() metrics {
	return metrics{}
}

func (m *metrics) recordAdd() {
	m.mu.Lock()
	m.adds++
	m.mu.Unlock()
}

func (m *metrics) addCount() int {
	m.mu.Lock()
	count := m.adds
	m.mu.Unlock()
	return count
}

func (m *metrics) recordDelete() {
	m.mu.Lock()
	m.deletes++
	m.mu.Unlock()
}

func (m *metrics) deleteCount() int {
	m.mu.Lock()
	count := m.deletes
	m.mu.Unlock()
	return count
}

func (m *metrics) recordList() {
	m.mu.Lock()
	m.lists++
	m.mu.Unlock()
}

func (m *metrics) listCount() int {
	m.mu.Lock()
	count := m.lists
	m.mu.Unlock()
	return count
}

func (m *metrics) recordLoad() {
	m.mu.Lock()
	m.loads++
	m.mu.Unlock()
}

func (m *metrics) loadCount() int {
	m.mu.Lock()
	count := m.loads
	m.mu.Unlock()
	return count
}

func (m *metrics) recordSave() {
	m.mu.Lock()
	m.saves++
	m.mu.Unlock()
}

func (m *metrics) saveCount() int {
	m.mu.Lock()
	count := m.saves
	m.mu.Unlock()
	return count
}

// snapshot 返回一个不共享内部状态的指标副本，供测试和诊断使用。
func (m *metrics) snapshot() metrics {
	m.mu.Lock()
	copied := metrics{
		adds:    m.adds,
		deletes: m.deletes,
		lists:   m.lists,
		loads:   m.loads,
		saves:   m.saves,
	}
	m.mu.Unlock()
	return copied
}
