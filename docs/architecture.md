# Microservices Performance Lab Architecture

## Goal

Build a realistic backend target for load testing, bottleneck analysis, and
observability practice.

The system models a small commerce platform. The API gateway is the public target
for Locust or k6. Downstream services expose separate APIs so you can later add
Prometheus metrics, Grafana dashboards, traces, database calls, Redis caching, and
failure injection service by service.

## Runtime Topology

```text
Load tool
  |
  v
API Gateway :8080
  |-- Identity Service  :8081
  |-- Catalog Service   :8082
  |-- Inventory Service :8083
  |-- Payment Service   :8084
  `-- Order Service     :8085
        |-- Identity Service
        |-- Catalog Service
        |-- Inventory Service
        `-- Payment Service
```

## Service Responsibilities

| Service | Responsibility | Performance angle |
| --- | --- | --- |
| Gateway | Public routing | Entry-point latency, route mix, downstream fan-out |
| Identity | Users and login | Auth traffic, small reads, login latency |
| Catalog | Products, search, recommendations | Read-heavy APIs, cache candidates |
| Inventory | Stock reads and reservation writes | Lock contention, write saturation |
| Payments | Payment authorization/capture | Slow downstream dependency |
| Orders | Checkout orchestration | Fan-out latency and cascading failures |

## Public Gateway APIs

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Gateway health |
| `POST` | `/api/auth/login` | Login a user |
| `GET` | `/api/users` | List users |
| `GET` | `/api/users/{id}` | Get user details |
| `GET` | `/api/catalog/products` | List products |
| `GET` | `/api/catalog/products/{sku}` | Get product details |
| `GET` | `/api/catalog/search?q=keyboard` | Search products |
| `GET` | `/api/catalog/recommendations` | Get recommendations |
| `GET` | `/api/inventory` | List stock |
| `GET` | `/api/inventory/{sku}` | Get stock for SKU |
| `POST` | `/api/inventory/reserve` | Reserve stock |
| `POST` | `/api/inventory/release` | Release stock |
| `POST` | `/api/payments/authorize` | Authorize payment |
| `POST` | `/api/payments/capture` | Capture payment |
| `POST` | `/api/orders` | Create order |
| `GET` | `/api/orders` | List created orders |
| `GET` | `/api/orders/{id}` | Get one order |
| `POST` | `/api/checkout` | Alias for order creation |

## Important User Journeys For Load Testing

### Browse Journey

```text
GET /api/catalog/products
GET /api/catalog/search?q=keyboard
GET /api/catalog/products/SKU-001
GET /api/inventory/SKU-001
```

This is read-heavy and should be high-throughput.

### Login And Browse Journey

```text
POST /api/auth/login
GET /api/users/u1001
GET /api/catalog/recommendations
GET /api/catalog/products/SKU-002
```

This mixes identity and catalog traffic.

### Checkout Journey

```text
POST /api/orders
```

One public request fans out to:

```text
Identity GET /users/{id}
Catalog GET /products/{sku}
Inventory POST /inventory/reserve
Payments POST /payments/authorize
```

This is the most useful flow for learning p95/p99 latency because one slow
downstream service can slow the entire user request.

## Bottleneck Experiments

| Experiment | How to create it | What to observe |
| --- | --- | --- |
| Slow catalog search | Set `CATALOG_SEARCH_DELAY_MS=200` | Gateway p95 rises for browse/search traffic |
| Slow payment provider | Set `PAYMENT_DELAY_MS=500` | Checkout p95/p99 rises, throughput falls |
| Inventory write contention | Increase checkout users | Order latency rises under reservation load |
| Large route mix | Combine browse, login, checkout users | Which journey dominates saturation |
| Error-rate behavior | Request invalid SKU or high quantities | Failed request rate and checks |

## Suggested Locust User Classes

| User class | Weight | Behavior |
| --- | ---: | --- |
| `BrowseUser` | 60 | Product list, search, product detail, inventory read |
| `LoggedInUser` | 25 | Login, user profile, recommendations |
| `CheckoutUser` | 15 | Create order with one or two items |

Start with low load:

```text
5 users, 1 user/sec spawn rate, 2 minutes
```

Then increase:

```text
25 users, 5 users/sec spawn rate, 5 minutes
100 users, 10 users/sec spawn rate, 10 minutes
```

## Observability Plan

Add observability in this order:

1. Prometheus metrics endpoint per service: request count, latency histogram, error count.
2. Grafana dashboard: RED metrics per service.
3. Runtime metrics: goroutines, memory, GC, CPU.
4. Tracing with OpenTelemetry: gateway request through order fan-out.
5. Logs with request IDs.

RED metrics:

```text
Rate: requests/sec
Errors: failed requests/sec or percentage
Duration: p50/p95/p99 latency
```
