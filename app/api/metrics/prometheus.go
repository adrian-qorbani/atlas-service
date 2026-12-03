package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
)

// RegisterPrometheus registers the existing application metrics
// with a Prometheus registry.
func RegisterPrometheus(reg prometheus.Registerer) error {
	collectors := []prometheus.Collector{
		prometheus.NewCounterFunc(
			prometheus.CounterOpts{
				Name: "atlas_http_requests_total",
				Help: "Total number of completed HTTP requests.",
			},
			func() float64 {
				return float64(m.requests.Value())
			},
		),

		prometheus.NewCounterFunc(
			prometheus.CounterOpts{
				Name: "atlas_http_errors_total",
				Help: "Total number of HTTP requests that returned errors.",
			},
			func() float64 {
				return float64(m.errors.Value())
			},
		),

		prometheus.NewCounterFunc(
			prometheus.CounterOpts{
				Name: "atlas_http_panics_total",
				Help: "Total number of recovered panics.",
			},
			func() float64 {
				return float64(m.panics.Value())
			},
		),
	}

	for _, collector := range collectors {
		if err := reg.Register(collector); err != nil {
			return fmt.Errorf("register prometheus collector: %w", err)
		}
	}

	return nil
}
