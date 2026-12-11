# Performance Lab Microservices

Small e-commerce-style backend for learning performance testing and observability.

The public entry point is the API gateway on port `8080`. Downstream services run on
separate ports so you can later test fan-out latency, bottlenecks, failures, and
service-level metrics.

## Services

| Service | Port | Responsibility |
| --- | ---: | --- |
| gateway | 8080 | Public API routing |
| identity | 8081 | Users and login |
| catalog | 8082 | Products, search, recommendations |
| inventory | 8083 | Stock reads and reservations |
| payments | 8084 | Payment authorization and capture |
| orders | 8085 | Order creation and read model |

## Run

```bash
go run ./cmd/identity
go run ./cmd/catalog
go run ./cmd/inventory
go run ./cmd/payments
go run ./cmd/orders
go run ./cmd/gateway
```

Run each command in a separate terminal when running without Docker.

With Docker Compose:

```bash
docker compose up --build
```

## Test Manually

```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/catalog/products
curl http://localhost:8080/api/catalog/search?q=keyboard
curl http://localhost:8080/api/users/u1001
curl http://localhost:8080/api/inventory/SKU-001
```

Create an order:

```bash
curl -X POST http://localhost:8080/api/orders \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"u1001","payment_method":"card","items":[{"sku":"SKU-001","quantity":1},{"sku":"SKU-003","quantity":2}]}'
```

Expected gateway health response:

```json
{"service":"api-gateway","status":"ok"}
```

## Useful Bottleneck Controls

Set these environment variables to inject latency without changing code:

| Variable | Service | Effect |
| --- | --- | --- |
| `IDENTITY_DELAY_MS` | identity | User reads |
| `IDENTITY_LOGIN_DELAY_MS` | identity | Login |
| `CATALOG_SEARCH_DELAY_MS` | catalog | Search |
| `CATALOG_DETAIL_DELAY_MS` | catalog | Product details |
| `INVENTORY_READ_DELAY_MS` | inventory | Stock reads |
| `INVENTORY_WRITE_DELAY_MS` | inventory | Reserve/release |
| `PAYMENT_DELAY_MS` | payments | Authorize/capture |
| `ORDER_WRITE_DELAY_MS` | orders | Order creation |
