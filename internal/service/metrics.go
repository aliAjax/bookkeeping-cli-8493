package service

type metrics struct {
	adds int
}

func newMetrics() metrics {
	return metrics{}
}

func (m *metrics) recordAdd() {
	m.adds++
}

func (m *metrics) addCount() int {
	return m.adds
}
