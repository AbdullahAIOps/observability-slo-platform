// Command demo-app is a tiny, dependency-free HTTP service that emits RED
// (Rate, Errors, Duration) metrics in Prometheus exposition format. It can
// inject latency and errors so the SLO / burn-rate alerting can be exercised
// end to end. No external modules — it compiles with the standard library only.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// ---- minimal Prometheus metrics (no client library) ----

var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type metrics struct {
	mu           sync.Mutex
	requests     map[string]uint64 // key: serialized labels -> count
	bucketCounts []uint64          // observations whose value falls in bucket i
	sum          float64
	count        uint64
}

func newMetrics() *metrics {
	return &metrics{
		requests:     make(map[string]uint64),
		bucketCounts: make([]uint64, len(durationBuckets)),
	}
}

func labelKey(method, path, code string) string {
	return fmt.Sprintf("method=%q,path=%q,code=%q", method, path, code)
}

func (m *metrics) observe(method, path string, code int, seconds float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.requests[labelKey(method, path, strconv.Itoa(code))]++

	m.sum += seconds
	m.count++
	for i, b := range durationBuckets {
		if seconds <= b {
			m.bucketCounts[i]++
			return
		}
	}
	// values larger than the last bucket are reflected only in +Inf / count
}

func (m *metrics) writeExposition(w http.ResponseWriter) {
	m.mu.Lock()
	defer m.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	fmt.Fprintln(w, "# HELP http_requests_total Total number of HTTP requests.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	for k, v := range m.requests {
		fmt.Fprintf(w, "http_requests_total{%s} %d\n", k, v)
	}

	fmt.Fprintln(w, "# HELP http_request_duration_seconds Duration of HTTP requests in seconds.")
	fmt.Fprintln(w, "# TYPE http_request_duration_seconds histogram")
	var cum uint64
	for i, b := range durationBuckets {
		cum += m.bucketCounts[i]
		fmt.Fprintf(w, "http_request_duration_seconds_bucket{le=%q} %d\n", strconv.FormatFloat(b, 'g', -1, 64), cum)
	}
	fmt.Fprintf(w, "http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", m.count)
	fmt.Fprintf(w, "http_request_duration_seconds_sum %g\n", m.sum)
	fmt.Fprintf(w, "http_request_duration_seconds_count %d\n", m.count)
}

// ---- HTTP plumbing ----

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

// instrument wraps a handler, records duration + status, and normalises the
// path label to the registered route to avoid unbounded cardinality.
func instrument(m *metrics, route string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next(rec, r)
		m.observe(r.Method, route, rec.code, time.Since(start).Seconds())
	}
}

func envFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	errorRate := envFloat("ERROR_RATE", 0.05) // fraction of /api/checkout that 5xx

	m := newMetrics()
	mux := http.NewServeMux()

	mux.HandleFunc("/", instrument(m, "/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, "demo-app: ok")
	}))

	mux.HandleFunc("/api/work", instrument(m, "/api/work", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(10+rand.Intn(290)) * time.Millisecond)
		fmt.Fprintln(w, "work done")
	}))

	mux.HandleFunc("/api/checkout", instrument(m, "/api/checkout", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(20+rand.Intn(180)) * time.Millisecond)
		if rand.Float64() < errorRate {
			http.Error(w, "checkout failed", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "checkout complete")
	}))

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) { m.writeExposition(w) })

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("demo-app listening on :%s (error_rate=%.3f)", port, errorRate)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
	log.Println("demo-app stopped")
}
