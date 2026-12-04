# Atlas-Service

**Atlas-Service** is a Go microservices project focused on software architecture, distributed systems, and cloud-native infrastructure.

It consists of two independently deployed Go services, a Next.js frontend, and PostgreSQL. The application runs on Kubernetes using kind and Kustomize, with a complete observability stack for metrics, logs, and distributed tracing.

Built as an independent engineering project inspired by the architectural patterns in [ardanlabs/service](https://github.com/ardanlabs/service).

![Atlas-Service Grafana Dashboard](./dashboard.png)

## Architecture

```text
                    kind Kubernetes Cluster
┌──────────────────────────────────────────────────────────┐
│                                                          │
│   Next.js Client -----> Sales Service                    |
│   :3001                  :3000                           │
│                              │                           │
│                    ┌─────────┴─────────┐                 │
│                    ▼                   ▼                 │
│              Auth Service         PostgreSQL             │
│                :6100                :5432                │
│                                                          │
├──────────────────────────────────────────────────────────┤
│                  Monitoring Namespace                    │
│                                                          │
│   Prometheus     Metrics collection                      │
│   Alloy          Kubernetes log collection               │
│   Loki           Log aggregation                         │
│   Tempo          Distributed trace storage               │
│   Grafana        Metrics, logs, and trace exploration    │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

### Core Services

- **Sales:** Handles application domains and business operations, delegating authentication and authorization to Auth.
- **Auth:** Provides RSA-based JWT authentication and policy-based authorization using Open Policy Agent (OPA).
- **Client:** Next.js frontend for interacting with the application.
- **Database:** PostgreSQL for persistent application data.

## Engineering Highlights

**Go application architecture**
- Standard-library HTTP architecture using `net/http`.
- Layered design separating transport, application, business, and infrastructure concerns.
- Explicit dependency injection and middleware composition.
- Domain isolation with delegate- and event-based communication.

**Authentication and authorization**
- RSA-signed JWTs with Key ID support.
- Centralized authentication and authorization through an independent service.
- OPA policies written in Rego.

**Kubernetes and deployment**
- Containerized services using Docker.
- Local Kubernetes deployment with kind.
- Kustomize-based application and infrastructure configuration.
- Separate application and monitoring namespaces.

## Observability

The monitoring stack is deployed independently from the application services.

| Component | Purpose |
|---|---|
| Prometheus | Application and Go runtime metrics |
| Grafana Alloy | Kubernetes container log collection |
| Loki | Centralized structured log storage |
| Tempo | Distributed trace storage |
| Grafana | Dashboards and telemetry exploration |

### Metrics

Both Go services expose Prometheus-compatible metrics, including HTTP request, error, and panic counters, alongside Go runtime and process metrics.

### Logging

Application logs are emitted as structured JSON. Alloy discovers application Pods, collects their container logs, and forwards them to Loki with Kubernetes metadata.

### Distributed Tracing

OpenTelemetry instrumentation captures HTTP requests and propagates trace context across service boundaries.

Traces are exported to Grafana Tempo using OTLP. A request passing through Sales and Auth can be inspected as a single distributed trace, including its parent-child span relationships.

Grafana also connects Loki and Tempo, allowing navigation between application logs and their corresponding distributed traces through trace IDs.

### Debugging and Profiling

Dedicated debug endpoints provide access to Go runtime diagnostics through `pprof`, `expvar`, and `statsviz`.

## Technology Stack

| Area | Technologies |
|---|---|
| Language | Go 1.25 |
| HTTP | `net/http`, custom middleware |
| Architecture | Layered architecture, DDD |
| Database | PostgreSQL, sqlx |
| Authentication | RSA JWT |
| Authorization | Open Policy Agent |
| Frontend | Next.js, TypeScript, Tailwind CSS |
| Containers | Docker |
| Orchestration | Kubernetes, kind, Kustomize |
| Metrics | Prometheus |
| Logging | Grafana Alloy, Loki |
| Tracing | OpenTelemetry, Grafana Tempo |
| Visualization | Grafana |
| Debugging | pprof, expvar, statsviz |

## Running Locally

### Prerequisites

- Docker
- Go 1.25+
- Node.js 20+
- kind
- kubectl
- Kustomize

### Deploy the Application

```bash
make dev-docker
make dev-up
make build
make dev-load-db
make dev-load
make dev-apply
```

### Deploy Monitoring

```bash
make dev-load-prometheus
make dev-load-grafana
make dev-load-loki
make dev-load-alloy

make dev-apply-monitoring
make dev-apply-grafana
make dev-apply-loki
make dev-apply-alloy
```

### Access the Services

Start local port forwarding:

```bash
make dev-forward-all
```

| Component | Address |
|---|---|
| Frontend | http://localhost:3001 |
| Grafana | http://localhost:3002 |
| Prometheus | http://localhost:9090 |
| Loki | http://localhost:3100 |
| Sales API | http://localhost:3000 |
| Auth API | http://localhost:6100 |

Development credentials: `admin@example.com / gophers`

## References

- [Ardan Labs Service](https://github.com/ardanlabs/service)
- [OpenTelemetry](https://opentelemetry.io/)
- [Prometheus](https://prometheus.io/)
- [Grafana](https://grafana.com/)
- [Open Policy Agent](https://www.openpolicyagent.org/)
- [Kubernetes](https://kubernetes.io/)
- [kind](https://kind.sigs.k8s.io/)
- [Kustomize](https://kustomize.io/)