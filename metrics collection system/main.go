package main

import (
	"fmt"
	"sync"
)

type Metrics struct {
	mu sync.RWMutex

	counters map[string]uint64
	gauges   map[string]float64
	histograms map[string][]uint64

	bounds []float64
}

func NewMetrics(bounds []float64) *Metrics {
	return &Metrics{
		counters:   make(map[string]uint64),
		gauges:     make(map[string]float64),
		histograms: make(map[string][]uint64),
		bounds:     append([]float64(nil), bounds...),
	}
}

// Counter: only increases.
func (m *Metrics) Inc(name string, value uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.counters[name] += value
}

// Gauge: can increase or decrease.
func (m *Metrics) SetGauge(name string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.gauges[name] = value
}

// Histogram: tracks observations in buckets.
func (m *Metrics) Observe(name string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	buckets, exists := m.histograms[name]

	if !exists {
		buckets = make([]uint64, len(m.bounds)+1)
	}

	for i, bound := range m.bounds {
		if value <= bound {
			buckets[i]++
		}
	}

	// +Inf bucket.
	buckets[len(m.bounds)]++

	m.histograms[name] = buckets
}

func (m *Metrics) Print() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	fmt.Println("Counters:", m.counters)
	fmt.Println("Gauges:", m.gauges)
	fmt.Println("Histograms:", m.histograms)
}

func main() {
	metrics := NewMetrics([]float64{
		0.1,
		0.5,
		1.0,
		2.0,
	})

	// Counter.
	metrics.Inc("http_requests_total", 1)
	metrics.Inc("http_requests_total", 1)

	// Gauge.
	metrics.SetGauge("active_connections", 10)

	// Histogram.
	metrics.Observe("request_duration_seconds", 0.2)
	metrics.Observe("request_duration_seconds", 0.8)
	metrics.Observe("request_duration_seconds", 1.5)

	metrics.Print()
}