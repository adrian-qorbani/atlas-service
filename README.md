# Atlas-Service

**Atlas-Service** is a production-oriented Go microservices project exploring software architecture, domain-driven design, authentication, observability, and Kubernetes-based deployment.

The system consists of two independently deployed Go services (Sales and Auth), a Next.js frontend, and a PostgreSQL database. It is deployed to a local Kubernetes cluster using kind and Kustomize.

The project emphasizes explicit architecture and minimal framework dependencies. HTTP routing, middleware composition, request handling, and dependency injection are implemented using Go's standard library, providing direct control over the application lifecycle and its underlying components.

Built as an independent engineering project based on the architectural patterns demonstrated in [ardanlabs/service](https://github.com/ardanlabs/service).

---

![Atlas-Service Grafana Dashboard](./dashboard.png)

---

## Architecture

Atlas-Service separates business functionality, authentication, and infrastructure into independently deployed components.

```text
┌─────────────────────────────────────────────────────────────────────┐
│                            kind Cluster                             │
│                                                                     │
│  ┌──────────────┐       ┌───────────────────────────────┐           │
│  │   Client     │       │        Sales Service         │           │
│  │   Next.js    │──────▶│          :3000                │           │
│  │   :3001      │       │                               │           │
│  └──────────────┘       │  Users / Products / Homes     │           │
│                         └───────────────┬───────────────┘           │
│                                         │                           │
│                         ┌───────────────┴──────────────┐            │
│                         │                              │            │
│                  ┌──────▼───────┐             ┌────────▼───┐        │
│                  │ Auth Service │             │ PostgreSQL │        │
│                  │    :6100     │             │    :5432   │        │
│                  │              │             │            │        │
│                  │ RSA JWT      │             └────────────┘        │
│                  │ Open Policy  │                                   │
│                  │ Agent (OPA)  │                                   │
│                  └──────────────┘                                   │
│                                                                     │
│  ┌──────────────────── Monitoring Namespace ────────────────────┐  │
│  │                                                               │  │
│  │  Prometheus :9090 ─────▶ Sales / Auth Metrics                 │  │
│  │                                                               │  │
│  │  Sales / Auth Logs ─────▶ Alloy ─────▶ Loki :3100             │  │
│  │                                                               │  │
│  │  Grafana :3000 ─────────▶ Prometheus / Loki                   │  │
│  │                                                               │  │
│  └───────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

### Core Services

**Sales Service**

Implements the primary business domains, including users, products, and homes. It handles business operations and delegates authentication and authorization to the dedicated Auth service.

**Auth Service**

Provides centralized authentication and authorization capabilities. It signs and validates RSA-based JWTs and evaluates authorization policies using Open Policy Agent (OPA).

**Client**

A Next.js frontend providing the user interface for interacting with the backend services.

**Database**

PostgreSQL provides persistent storage for the application domains.

---

## Application Architecture

The Go services follow a layered architecture with explicit separation of responsibilities and dependencies.

```text
api/          HTTP handlers, middleware, and routing
app/          Application services and request translation
business/     Domain logic and business rules
foundation/   Infrastructure primitives and shared utilities
```

Each layer has a defined responsibility. Business logic remains independent of HTTP transport concerns, while infrastructure dependencies are introduced through explicit composition and dependency injection.

### Request Lifecycle

A typical authenticated HTTP request passes through the following components:

```text
POST /users
    │
    ├── Logger          Structured JSON request logging and trace ID
    ├── Errors          Centralized error handling
    ├── Metrics         Request and error instrumentation
    ├── Panics          Panic recovery
    ├── Authenticate    JWT validation through Auth Service
    ├── Authorize       OPA policy evaluation
    │
    ├── HTTP Handler    Request decoding and validation
    ├── Application     HTTP-to-domain translation
    ├── Business Logic  Domain operations and rules
    └── Data Access     PostgreSQL queries
```

---

## Design Decisions

### Standard Library HTTP Architecture

The HTTP layer is built on Go's `net/http` package rather than a full-featured web framework.

Routing, middleware composition, error handling, and request context propagation are implemented explicitly. Handlers return errors to a centralized error-handling mechanism, and requests receive UUID-based trace identifiers through context propagation.

### Domain Isolation and Delegation

Business domains are kept independent of one another. Cross-domain interactions use a delegate and event-based approach rather than direct dependencies between domain packages.

For example, when a user is deleted, the user domain publishes a `user/deleted` event. Other domains, such as homes and products, can react independently to that event.

### Policy-Based Authorization

Authorization rules are defined in Rego policies and evaluated by Open Policy Agent rather than being embedded directly into application code.

This separates authorization decisions from business implementation and allows policies to evolve independently.

### RSA-Based JWT Authentication

The Auth service uses RSA key pairs to sign and verify JWTs.

Keys are identified through UUID-based Key IDs (KIDs), which are embedded in JWT headers. This allows verification logic to select the appropriate public key and supports key rotation without requiring all existing tokens to become immediately invalid.

### Explicit Dependency Injection

Dependencies are constructed and passed through the application's composition root, beginning in `main.go` and flowing into the application components and handlers.

This avoids hidden global dependencies and makes component relationships explicit.

---

## Observability

Observability is implemented as part of the infrastructure rather than being limited to application-level logging.

The monitoring stack is deployed independently in the Kubernetes `monitoring` namespace.

### Metrics: Prometheus

Both Sales and Auth expose metrics through dedicated debug endpoints.

Prometheus collects:

- HTTP request, error, and panic counters.
- Go runtime metrics.
- Process CPU and memory metrics.
- Goroutine and heap allocation statistics.

Existing `expvar` instrumentation is exposed through Prometheus-compatible metrics endpoints. Prometheus periodically scrapes both services using their internal Kubernetes service addresses.

### Visualization: Grafana

Grafana provides centralized visualization for application metrics and logs through provisioned data sources.

The **Atlas-Service Overview** dashboard includes:

- Service scrape health
- Process CPU utilization
- Resident memory usage
- Go heap allocation
- Goroutine count
- HTTP request rates
- HTTP error rates
- HTTP panic rates

The **Atlas-Service Logs** dashboard includes:

- Log ingestion rate
- Log level distribution
- Readiness failure counts
- Application error rates
- Recent application logs
- Readiness failure details

Dashboard configuration is version-controlled and provisioned through Kubernetes ConfigMaps.

### Log Aggregation: Loki and Alloy

Application logs are emitted as structured JSON lines by the Go services.

Grafana Alloy discovers application Pods through Kubernetes service discovery, collects their container logs, and forwards them to Loki.

The collection pipeline is:

```text
Sales / Auth Containers
          │
          ▼
     Grafana Alloy
          │
          ▼
        Loki
          │
          ▼
       Grafana
```

Logs retain their original JSON structure and are queryable through Grafana using LogQL.

Kubernetes metadata such as namespace, Pod, container, and application labels is attached during collection.

### Debugging and Profiling

The services expose dedicated debug endpoints for runtime inspection and performance analysis:

- `pprof` for CPU, memory, and execution profiling.
- `expvar` for application-level runtime variables.
- `statsviz` for visualizing Go runtime statistics.

These endpoints are exposed separately from the main application HTTP interfaces.

### Distributed Tracing: Planned

Distributed tracing is the next observability milestone.

The planned implementation uses OpenTelemetry instrumentation in the Go services and Grafana Tempo for trace storage and querying. The objective is to follow requests across service boundaries and correlate traces with existing structured application logs.

---

## Technology Stack

| Category | Technology |
|---|---|
| Language | Go 1.25 |
| HTTP | `net/http`, custom middleware and routing |
| Architecture | Domain-driven design, layered architecture |
| Database | PostgreSQL 18, sqlx |
| Migrations | ardanlabs/darwin |
| Authentication | RSA JWT |
| Authorization | Open Policy Agent (Rego) |
| Configuration | ardanlabs/conf |
| Frontend | Next.js 16, TypeScript, Tailwind CSS |
| Containers | Docker, multi-stage builds, Alpine |
| Orchestration | Kubernetes, kind, Kustomize |
| Metrics | Prometheus, expvar |
| Logging | Structured JSON logging |
| Log Collection | Grafana Alloy |
| Log Storage | Grafana Loki |
| Visualization | Grafana |
| Debugging | pprof, statsviz |

---

## Running Locally

### Prerequisites

- Docker
- Go 1.25+
- Node.js 20+
- kind
- kubectl
- Kustomize

### Build and Deploy

The following commands build the application images and deploy the core services to a local kind cluster.

```bash
# Install Go development tools
make dev-gotooling

# Pull required container images
make dev-docker

# Create the Kubernetes cluster
make dev-up

# Build application images
make build

# Load PostgreSQL and application images into kind
make dev-load-db
make dev-load

# Deploy application services
make dev-apply
```

### Deploy Monitoring Infrastructure

The monitoring stack is deployed separately from the application services.

```bash
# Load monitoring images into kind
make dev-load-prometheus
make dev-load-grafana
make dev-load-loki
make dev-load-alloy

# Deploy Prometheus
make dev-apply-monitoring

# Deploy Grafana
make dev-apply-grafana

# Deploy Loki
make dev-apply-loki

# Deploy Alloy
kustomize build zarf/k8s/monitoring/alloy | kubectl apply -f -
kubectl rollout status --namespace=monitoring --watch --timeout=120s deployment/alloy
```

### Verify Deployment

```bash
make dev-status
```

The application workloads are deployed in the `sales-system` namespace, while monitoring components run in the `monitoring` namespace.

### Access Services

Start the local port forwards:

```bash
make dev-forward-all
```

| Component | Local Address |
|---|---|
| Next.js Client | http://localhost:3001 |
| Grafana | http://localhost:3002 |
| Prometheus | http://localhost:9090 |
| Loki | http://localhost:3100 |
| Sales API | http://localhost:3000 |
| Auth API | http://localhost:6100 |
| Sales Debug | http://localhost:3010 |
| Auth Debug | http://localhost:6110 |

The Grafana and Prometheus interfaces provide access to the monitoring infrastructure. Loki can also be queried through Grafana Explore.

The frontend can be accessed at `http://localhost:3001`.

Development credentials: `admin@example.com / gophers`

---

## API Endpoints

The following table summarizes the primary application endpoints.

| Method | Path | Access |
|---|---|---|
| `GET` | `/users` | Admin |
| `GET` | `/users/{id}` | Admin or self |
| `POST` | `/users` | Admin |
| `PUT` | `/users/{id}` | Admin or self |
| `PUT` | `/users/role/{id}` | Admin |
| `DELETE` | `/users/{id}` | Admin or self |
| `GET` | `/products` | Admin |
| `GET` | `/homes` | Admin |
| `GET` | `/liveness` | Public |
| `GET` | `/readiness` | Public |

---

## References

- [ardanlabs/service](https://github.com/ardanlabs/service) - Go service architecture and engineering patterns.
- [Open Policy Agent](https://www.openpolicyagent.org/) - Policy-based authorization.
- [Prometheus](https://prometheus.io/) - Metrics collection and monitoring.
- [Grafana](https://grafana.com/) - Metrics visualization and dashboards.
- [Grafana Loki](https://grafana.com/oss/loki/) - Log aggregation and querying.
- [Grafana Alloy](https://grafana.com/docs/alloy/latest/) - OpenTelemetry-compatible telemetry collector and log pipeline.
- [Kubernetes](https://kubernetes.io/) - Container orchestration.
- [kind](https://kind.sigs.k8s.io/) - Local Kubernetes clusters using Docker.
- [Kustomize](https://kustomize.io/) - Kubernetes configuration management.