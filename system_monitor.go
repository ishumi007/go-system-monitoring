// System Monitor Service
// Exposes Prometheus metrics for CPU and memory usage
// Used by Prometheus and Grafana in a Dockerized monitoring stack


package main

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shirou/gopsutil/v3/cpu"
)

// Prometheus metrics
var (
	cpuUsage = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "cpu_usage_percent",
		Help: "Current CPU usage percentage",
	})

	memoryUsage = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "memory_usage_mb",
		Help: "Current memory usage in MB",
	})
)

func getCPUPercent() float64 {
	percentages, err := cpu.Percent(1*time.Second, false)
	if err != nil {
		return 0
	}
	return percentages[0]
}

func getMemoryUsage() float64 {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	return float64(mem.Alloc) / 1024 / 1024
}

// Periodically update metrics
func recordMetrics() {
	for {
		cpuUsage.Set(getCPUPercent())
		memoryUsage.Set(getMemoryUsage())
		time.Sleep(5 * time.Second)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	fmt.Println("Starting System Monitor with Prometheus...")

	// Register metrics
	prometheus.MustRegister(cpuUsage)
	prometheus.MustRegister(memoryUsage)

	// Start metric updater
	go recordMetrics()

	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Listening on :8080")
	http.ListenAndServe(":8080", nil)
}
