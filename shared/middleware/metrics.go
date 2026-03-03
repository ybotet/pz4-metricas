package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ybotet/pz4-metricas/shared/metrics"
)

// MetricsMiddleware crea un middleware que registra métricas de Prometheus
func MetricsMiddleware(metrics *metrics.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Normalizar la ruta para evitar alta cardinalidad
			//    Convierte /v1/tasks/123 en /v1/tasks/{id}
			route := normalizeRoute(r.URL.Path)

			// 2. Incrementar el gauge de peticiones en curso
			metrics.RequestsInFlight.Inc()
			defer metrics.RequestsInFlight.Dec()

			// 3. Crear un writer personalizado para capturar el status code
			wrapper := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// 4. Medir el tiempo de inicio
			start := time.Now()

			// 5. Ejecutar el siguiente handler (la lógica real)
			next.ServeHTTP(wrapper, r)

			// 6. Calcular duración
			duration := time.Since(start).Seconds()

			// 7. Registrar métricas
			//    - Contador total con método, ruta normalizada y código de estado
			metrics.RequestsTotal.WithLabelValues(
				r.Method,
				route,
				strconv.Itoa(wrapper.statusCode),
			).Inc()

			//    - Duración con método y ruta normalizada
			metrics.RequestDuration.WithLabelValues(
				r.Method,
				route,
			).Observe(duration)
		})
	}
}

// statusResponseWriter es un wrapper para capturar el código de estado HTTP
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captura el código de estado antes de escribirlo
func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// normalizeRoute convierte rutas con IDs en plantillas
// Ejemplo: /v1/tasks/123 -> /v1/tasks/{id}
func normalizeRoute(path string) string {
	// Esta es una versión simplificada para empezar
	// Más adelante podemos hacerla más sofisticada
	
	// Si la ruta tiene más de 3 segmentos, asumimos que el último es un ID
	parts := strings.Split(strings.Trim(path, "/"), "/")
	
	// Rutas conocidas que queremos normalizar
	if len(parts) >= 3 && parts[0] == "v1" && parts[1] == "tasks" {
		if len(parts) == 3 {
			// /v1/tasks/123 -> /v1/tasks/{id}
			return "/v1/tasks/{id}"
		}
		if len(parts) == 4 && parts[3] == "done" {
			// /v1/tasks/123/done -> /v1/tasks/{id}/done
			return "/v1/tasks/{id}/done"
		}
	}
	
	// Si no coincide con patrones conocidos, devolvemos la ruta original
	return path
}