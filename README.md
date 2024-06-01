# Palantir Proxy

Palantir Proxy is a modern, high-performance reverse proxy and load balancer for microservices architecture inspired by Traefik. It features dynamic service discovery, zero-downtime hot-reloading, resilience mechanisms (circuit breaking, retries, rate limiting), multi-protocol support (HTTP/1.1, HTTP/2, WebSockets, gRPC), Prometheus metrics, structured JSON access logging, REST management API, and an embedded dark glassmorphism Web Dashboard.

## Features

- Dynamic Service Discovery: Automatic discovery of container workloads via Docker Engine socket and file config watchers.
- Resilience and Health Monitoring: Circuit breakers with finite state machines (Closed, Open, Half-Open), token-bucket rate limiting, exponential backoff retries, and background HTTP/TCP health checks.
- Multi-Protocol Support: Full proxy support for HTTP/1.1, HTTP/2 (h2c), WebSockets connection hijacking, and gRPC trailers.
- Observability: Prometheus text format endpoint (/metrics) and structured JSON access logger.
- Embedded Management UI: Sleek dark glassmorphism Web Dashboard compiled directly into the single binary executable.

## Requirements

- Go >= 1.14
- Docker (optional for container discovery)

## Installation

### Build from source

```bash
go build -o palantir.exe ./cmd/palantir
```

## Quick Start

### Basic configuration

Create a `palantir.yaml` file to define routes and backend targets:

```yaml
port: 8080
routes:
  - id: user-service
    host: users.local
    path_prefix: /users
    priority: 1
    targets:
      - url: http://127.0.0.1:8081
        weight: 1
  - id: order-service
    host: orders.local
    path_prefix: /orders
    priority: 1
    targets:
      - url: http://127.0.0.1:8082
        weight: 1
```

### Running the proxy

```bash
./palantir.exe
```

Access the Web Dashboard at: `http://localhost:8080/dashboard/`

## Architecture

1. Core Router (`pkg/router`): Evaluates incoming HTTP headers and path rules to select matching routes.
2. Load Balancer (`pkg/loadbalancer`): Thread-safe Round Robin target selector with atomic counter distribution.
3. Resilience Middlewares (`pkg/middleware`): Token bucket rate limiters, exponential retries, and circuit breakers.
4. Service Discovery (`pkg/provider`): Docker socket label parser and dynamic route loader.
5. Observability (`pkg/metrics`, `pkg/logging`): Prometheus metrics exporter and structured JSON access logs.
6. Management API (`pkg/api`): REST API for dynamic route creation and monitoring without service restarts.

## REST API Reference

### Create a dynamic route

```http
POST /api/v1/routes
Content-Type: application/json

{
  "id": "billing-service",
  "host": "billing.local",
  "path_prefix": "/billing",
  "target_url": "http://127.0.0.1:9090"
}
```

## Running Tests

Execute the complete unit test suite across all packages:

```bash
go test -v ./...
```

## License

This project was developed by Wesley Lima and is licensed under the MIT License.
