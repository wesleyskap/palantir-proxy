# Palantir Proxy

Palantir Proxy is a modern, high-performance reverse proxy and load balancer for microservices architecture inspired by Traefik. It features dynamic service discovery, zero-downtime hot-reloading, resilience mechanisms (circuit breaking, retries, rate limiting), advanced load balancing (Round Robin, Weighted, Least Connections), header & path rewriting, in-memory response caching, multi-protocol support (HTTP/1.1, HTTP/2, WebSockets, gRPC), Prometheus metrics, structured JSON access logging, REST management API, and an embedded dark glassmorphism Web Dashboard.

## Features

- Dynamic Service Discovery: Automatic discovery of container workloads via Docker Engine socket and file config watchers.
- Advanced Load Balancing: Atomic Round Robin, Weighted Round Robin (`pkg/loadbalancer/weighted.go`), and Least Connections (`pkg/loadbalancer/least_conn.go`).
- Header & Path Rewriting: Prefix stripping, URL rewriting, and custom header injection (`pkg/middleware/rewrite.go`).
- In-Memory Response Caching: RFC Cache-Control header evaluation with TTL and automatic memory reclamation (`pkg/middleware/cache.go`).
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
        weight: 3
      - url: http://127.0.0.1:8082
        weight: 1
  - id: order-service
    host: orders.local
    path_prefix: /orders
    priority: 1
    targets:
      - url: http://127.0.0.1:8083
        weight: 1
```

### Running the proxy

```bash
./palantir.exe
```

Access the Web Dashboard at: `http://localhost:8080/dashboard/`

## Running Tests

Execute the complete unit test suite across all packages:

```bash
go test -v ./...
```

## License

This project was developed by Wesley Lima and is licensed under the MIT License.
