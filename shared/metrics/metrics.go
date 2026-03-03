package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics estructura que agrupa todas las métricas
type Metrics struct {
	RequestsTotal   *prometheus.CounterVec
	RequestDuration *prometheus.HistogramVec
	RequestsInFlight prometheus.Gauge
}

// NewMetrics crea y registra todas las métricas
func NewMetrics(serviceName string) *Metrics {
	// Espacio de nombres para identificar el servicio
	const namespace = "pz4" // pz4 = práctica 4, puedes cambiarlo

	// Subsystem = nombre del servicio (tasks, auth, etc)
	subsystem := serviceName

	return &Metrics{
		// 1. Contador de peticiones totales
		RequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "http_requests_total",
				Help:      "Total number of HTTP requests",
			},
			[]string{"method", "route", "status"},
		),

		// 2. Histograma de duración
		RequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "http_request_duration_seconds",
				Help:      "Duration of HTTP requests in seconds",
				Buckets:   []float64{0.01, 0.05, 0.1, 0.3, 1, 3}, // buckets personalizados como pide la práctica
			},
			[]string{"method", "route"},
		),

		// 3. Gauge de peticiones en curso
		RequestsInFlight: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "http_requests_in_flight",
				Help:      "Current number of HTTP requests in flight",
			},
		),
	}
}