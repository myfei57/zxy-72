package ns

type Metrics struct {
	counters map[string]int
	gauges   map[string]float64
	samples  map[string][]float64
}

func NewMetrics() *Metrics {
	return &Metrics{
		counters: map[string]int{},
		gauges:   map[string]float64{},
		samples:  map[string][]float64{},
	}
}

func (m *Metrics) Inc(name string) {
	m.counters[name]++
}

func (m *Metrics) Add(name string, delta int) {
	m.counters[name] += delta
}

func (m *Metrics) Set(name string, value float64) {
	m.gauges[name] = value
}

func (m *Metrics) Observe(name string, value float64) {
	m.samples[name] = append(m.samples[name], value)
}

func (m *Metrics) Get(name string) int {
	return m.counters[name]
}

func (m *Metrics) Gauge(name string) float64 {
	return m.gauges[name]
}

func (m *Metrics) Average(name string) float64 {
	values := m.samples[name]
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func (m *Metrics) Snapshot() map[string]any {
	return map[string]any{
		"counters": m.counters,
		"gauges":   m.gauges,
	}
}
