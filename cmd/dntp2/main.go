package main

import (
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"time"
)

var (
	buildVersion = "dev"
	buildCommit  = "none"
	buildTime    = "unknown"
)

var startTime = time.Now()

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func uptime() time.Duration {
	return time.Since(startTime)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"uptime_sec": int64(uptime().Seconds()),
	})
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	// Placeholder for future checks
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ready",
	})
}

func uptimeHandler(w http.ResponseWriter, r *http.Request) {
	u := uptime()
	writeJSON(w, http.StatusOK, map[string]any{
		"uptime":     u.String(),
		"uptime_sec": int64(u.Seconds()),
	})
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]any{
		"service":    getenv("SERVICE_NAME", "app"),
		"version":    buildVersion,
		"commit":     buildCommit,
		"build_time": buildTime,
		"hostname":   host,
		"pid":        os.Getpid(),
		"start_time": startTime.UTC().Format(time.RFC3339),
		"go_version": runtime.Version(),
	})
}

func debugRuntimeHandler(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	writeJSON(w, http.StatusOK, map[string]any{
		"goroutines": runtime.NumGoroutine(),
		"gomaxprocs": runtime.GOMAXPROCS(0),
		"memory": map[string]any{
			"alloc_bytes": m.Alloc,
			"heap_alloc":  m.HeapAlloc,
			"heap_sys":    m.HeapSys,
			"sys_bytes":   m.Sys,
			"total_alloc": m.TotalAlloc,
		},
		"gc": map[string]any{
			"num_gc":          m.NumGC,
			"pause_total_ns":  m.PauseTotalNs,
			"last_gc_unix_ns": m.LastGC,
		},
	})
}

func main() {
	port := getenv("PORT", "18889")

	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/ready", readyHandler)
	mux.HandleFunc("/uptime", uptimeHandler)
	mux.HandleFunc("/info", infoHandler)
	mux.HandleFunc("/debug/runtime", debugRuntimeHandler)

	// Root
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
