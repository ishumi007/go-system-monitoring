📊 Go System Monitoring Platform

Go · Prometheus · Grafana · Docker · Docker Compose

A production-style system monitoring platform built using Go, Prometheus, and Grafana, fully containerized with Docker and orchestrated via Docker Compose.

This project demonstrates real-world DevOps practices including observability, monitoring, containerization, and concurrent systems programming in Go.

🔍 Why this project matters

Monitoring is a core DevOps responsibility.
This project mirrors how real production systems are monitored:

A Go service collects system metrics

Prometheus scrapes and stores time-series data

Grafana visualizes metrics in real time

Everything runs in containers with a single command

This is not a toy project — it reflects industry-standard monitoring pipelines.

🧠 Architecture Overview
+-------------------------+
|   Go System Monitor     |
|  (/metrics, /health)    |
+------------+------------+
             |
             |  scrape (HTTP)
             v
+-------------------------+
|      Prometheus         |
|  Time-series Database   |
+------------+------------+
             |
             |  query
             v
+-------------------------+
|        Grafana          |
|  Dashboards & Graphs    |
+-------------------------+

🚀 Features

Concurrent CPU & memory metric collection using goroutines and channels

Prometheus-compatible /metrics endpoint

/health endpoint for service health checks

Pull-based monitoring using Prometheus

Real-time dashboards with Grafana

Multi-stage Docker build for a lightweight, production-ready image

One-command startup using Docker Compose

🛠 Tech Stack
Category	Technology
Language	Go
Monitoring	Prometheus
Visualization	Grafana
Containers	Docker
Orchestration	Docker Compose
Concurrency	Goroutines, Channels
📂 Project Structure
.
├── system_monitor.go
├── Dockerfile
├── docker-compose.yml
├── prometheus.yml
├── go.mod
├── go.sum
├── README.md
└── screenshots/
    ├── grafana-cpu.png
    ├── grafana-memory.png
    └── prometheus-targets.png

▶️ How to Run (One Command)
Prerequisites

Docker

Docker Compose

Start the full monitoring stack
docker compose up

🌐 Access Services
Service	URL
Go Service Health	http://localhost:8080/health

Metrics Endpoint	http://localhost:8080/metrics

Prometheus UI	http://localhost:9090

Grafana UI	http://localhost:3000
Grafana Login

Username: admin

Password: admin

📈 Dashboards
Grafana Visualizations

CPU Usage (%)

Memory Usage (MB)

Screenshots are available in the screenshots/ directory.

🧪 Monitoring Design Decisions

Pull-based monitoring chosen for reliability and scalability

Metrics collected concurrently to minimize latency

Clear separation of concerns:

Collection → Go service

Storage → Prometheus

Visualization → Grafana

🎯 What this project demonstrates

Practical DevOps monitoring skills

Production-style observability pipeline

Backend systems programming in Go

Docker & Docker Compose expertise

Understanding of Prometheus & Grafana internals

Clean, reproducible infrastructure setup

📌 Future Improvements

Alerting rules (CPU > 80%, memory thresholds)

Persistent storage for Prometheus & Grafana

Kubernetes deployment

Additional system metrics (disk, network)

Authentication and rate limiting

👤 Author
Ishu Mishra
Focused on DevOps, backend systems, and cloud-native tooling