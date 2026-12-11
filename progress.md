# Performance Engineering Learning Journey

## Goal

Become strong enough in performance testing/performance engineering to confidently qualify for senior/lead-level roles, despite not having formal 5 years of dedicated performance testing experience.

The focus is NOT on pretending to have fake experience.

The focus is on:
- building real systems
- understanding bottlenecks
- understanding infrastructure
- creating real-world projects
- developing debugging skills
- creating portfolio proof

Positioning target:

> Senior Automation + Backend + Performance Engineer

---

# Core Realization

Existing experience already overlaps heavily with performance engineering:

- backend automation
- microservices
- gRPC
- CI/CD
- Docker
- multithreading
- distributed systems
- infrastructure optimization
- API automation
- backend-heavy testing

The missing areas are mainly:
- performance tools
- metrics analysis
- observability
- bottleneck investigation
- load modeling
- performance terminology

---

# Recommended Technology Stack

## Performance Testing
- k6

## Monitoring / Observability
- Grafana
- Prometheus
- Jaeger
- OpenTelemetry

## Infrastructure
- Docker
- Docker Compose

## Backend
- Go
- REST APIs
- gRPC

## Database
- PostgreSQL

## Caching
- Redis

## CI/CD
- GitHub Actions

---

# Important Philosophy

Do NOT learn through:
- endless tutorials
- passive video watching
- memorizing documentation

Learn through:
- building
- breaking systems
- measuring
- fixing
- observing metrics
- writing findings

Main principle:

> Build one thing.
> Test one thing.
> Observe one thing.
> Learn one thing.

---

# Performance Engineering Concepts To Learn

## Types of Testing
- Load testing
- Stress testing
- Spike testing
- Soak testing
- Capacity testing
- Scalability testing

## Metrics
- Throughput
- TPS
- Response time
- P90/P95/P99 latency
- Error rate
- CPU usage
- Memory usage
- GC pauses
- Saturation

## System Concepts
- Connection pools
- Thread pools
- Horizontal scaling
- Caching
- DB bottlenecks
- Queue systems
- Rate limiting
- Retries
- Circuit breakers

---

# Skills Expected From Senior Performance Engineers

Not just:
- running tools
- recording scripts

But:
- bottleneck analysis
- system debugging
- observability
- infra understanding
- JVM understanding
- scalability analysis
- performance reporting
- production issue investigation

---

# Deep Topics To Learn Later

## HTTP Internals
- TCP handshake
- keep-alive
- HTTP/1.1 vs HTTP/2
- TLS overhead
- sockets
- DNS resolution
- compression
- payload sizes

## Concurrency
- virtual users
- async requests
- event loops
- ramp-up
- think time
- arrival rate
- burst traffic

## Databases
- indexing
- slow queries
- connection pools
- locking
- deadlocks
- query plans

## JVM Performance
- heap vs stack
- garbage collection
- GC pauses
- memory leaks
- thread dumps
- heap dumps

## Linux Basics
- top
- htop
- vmstat
- iostat
- netstat
- load average
- memory pressure

## Observability
- metrics
- traces
- logs
- RED metrics
- USE metrics

## Cloud + Containers
- Kubernetes basics
- autoscaling
- resource limits
- pod scaling

## Queue Systems
- Kafka basics
- RabbitMQ basics
- eventual consistency

## Resilience Patterns
- retries
- circuit breakers
- timeouts
- rate limiting
- fallback handling

---

# Planned Learning Project

Main project:

```text
performance-engineering-lab
```

Planned architecture over time:

```text
REST APIs
gRPC services
PostgreSQL
Redis
Docker Compose
k6 load tests
Prometheus metrics
Grafana dashboards
CI/CD performance gates
```

---

# Long-Term Learning Roadmap

## Stage 1
Build a small API.

## Stage 2
Write first k6 performance test.

## Stage 3
Add thresholds and assertions.

## Stage 4
Create realistic load scenarios.

## Stage 5
Add Prometheus + Grafana monitoring.

## Stage 6
Intentionally create bottlenecks.

## Stage 7
Analyze and fix bottlenecks.

## Stage 8
Add CI/CD performance gates.

## Stage 9
Add gRPC benchmarking.

## Stage 10
Create reports and portfolio-quality documentation.

---

# Real Bottleneck Scenarios Planned

## Database bottleneck
- missing indexes
- slow queries

## Connection pool saturation
- limited DB connections

## Cache impact
- Redis enabled vs disabled

## Latency injection
- artificial downstream delays

## Throughput analysis
- scaling behavior under load

---

# Reporting Structure

For every experiment:

```md
# Objective
# Load Model
# Metrics
# Bottleneck
# Root Cause
# Fix
# Results After Fix
# Recommendation
```

Goal:
learn engineering analysis, not just tool usage.

---

# Resume Positioning Strategy

Instead of saying:

> Performed performance testing

Position experience like:

- Engineered scalable load testing framework
- Conducted latency and throughput analysis
- Integrated performance regression checks into CI/CD
- Built observability dashboards
- Analyzed JVM and infrastructure metrics
- Performed REST and gRPC benchmarking

---

# Current Learning Rule

Do NOT move forward too fast.

Only proceed when:
- current step is fully understood
- current setup works locally
- concepts are clear

---

# Current Step In Progress

## Step 1: Create Small Go API

Current target:
build only a minimal Go API with one endpoint.

Endpoint:

```text
GET /health
```

Folder structure:

```text
performance-engineering-lab/
  app/
```

Commands:

```bash
mkdir performance-engineering-lab
cd performance-engineering-lab
mkdir app
cd app
go mod init performance-lab-api
```

main.go:

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status": "ok",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/health", healthHandler)

	log.Println("API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Run:

```bash
go run main.go
```

Test:

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{"status":"ok"}
```

Important:
Do not move forward until this step is complete.

---

# Ultimate End Goal

Become capable of:
- designing performance frameworks
- analyzing bottlenecks
- understanding distributed systems under load
- building observability dashboards
- integrating performance into CI/CD
- explaining scaling behavior confidently in interviews

Target identity:

> Performance Engineering + Automation + Backend Systems Engineer