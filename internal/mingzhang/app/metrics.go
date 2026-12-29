package app

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
)

var httpRequests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "mingzhang_http_requests_total", Help: "Mingzhang HTTP requests."}, []string{"method", "route", "status"})
var httpDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "mingzhang_http_request_duration_seconds", Help: "Mingzhang HTTP request duration.", Buckets: prometheus.DefBuckets}, []string{"method", "route"})

func init() { prometheus.MustRegister(httpRequests, httpDuration) }

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		begin := time.Now()
		next.ServeHTTP(writer, r)
		route := r.URL.Path
		if current := mux.CurrentRoute(r); current != nil {
			if template, err := current.GetPathTemplate(); err == nil {
				route = template
			}
		}
		httpRequests.WithLabelValues(r.Method, route, strconv.Itoa(writer.status)).Inc()
		httpDuration.WithLabelValues(r.Method, route).Observe(time.Since(begin).Seconds())
	})
}
