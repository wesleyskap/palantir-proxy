# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [1.3.0] - 2024-09-03

### Added
- **In-Memory Response Caching (`pkg/middleware/cache.go`)**: Response caching engine for GET/HEAD methods with TTL expiration, Cache-Control header evaluation, and `PurgeExpired` memory cleanup.

## [1.2.0] - 2024-08-16

### Added
- **Header Modification Middleware (`pkg/middleware/rewrite.go`)**: Custom request/response header injection and deletion.
- **URL Path Rewriter Middleware (`pkg/middleware/rewrite.go`)**: Prefix stripping, prepending, and path sanitization.

## [1.1.0] - 2024-07-24

### Added
- **Weighted Round-Robin Balancer (`pkg/loadbalancer/weighted.go`)**: Proportional traffic distribution based on configured backend weights.
- **Least Connections Balancer (`pkg/loadbalancer/least_conn.go`)**: Active in-flight request tracking with atomic target assignment.

## [1.0.0] - 2024-06-01

### Added
- **Dynamic Reverse Proxy & Router Engine**: Full support for Host, Path, and PathPrefix request matching.
- **Round Robin Load Balancer**: Atomic target selection across healthy backend pools.
- **Resilience Middlewares**: Consecutive failure Circuit Breaker, token-bucket Rate Limiter, and exponential Retries.
- **Multi-Protocol Support**: Full proxying for HTTP/1.1, HTTP/2, WebSockets, and gRPC.
- **Observability Exporters**: Prometheus metrics (/metrics) and structured JSON logging.
- **Embedded Web Dashboard**: Glassmorphism management UI.
- **Docker Auto-Discovery**: Automatic discovery from local Docker socket.
