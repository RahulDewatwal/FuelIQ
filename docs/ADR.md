# ARCHITECTURE DECISION RECORDS (ADR)

**Project:** FuelIQ
**Architect:** Chief Software Architect
**Standard:** Google Engineering ADR Format

---

## ADR-001: Monorepo Repository Structure
**Status:** Accepted
**Context:** FuelIQ requires multiple distinct services (Mobile, Backend Go, Backend Python, Web React, Infrastructure) that share common API contracts and data models.
**Problem:** Should we use a Polyrepo (one repo per service) or a Monorepo?
**Options Considered:**
1.  **Polyrepo:** Separate repos for mobile, backend-go, backend-python, web.
2.  **Monorepo:** Single repository containing all codebases managed via workspaces.
**Decision:** Monorepo.
**Consequences:**
*   **Pros:** Atomic commits across API contracts and implementations (e.g., update OpenAPI spec and Go client simultaneously). Simplified dependency management. Unified CI/CD pipelines.
*   **Cons:** Large repository size over time. CI complexity (need build path filters to avoid running web tests on Go code changes).
*   **Scalability Impact:** High. Google internally uses monorepos (Piper) successfully at massive scale.
*   **Migration Strategy:** If it becomes unmanageable, we can split into modular repos using automated tooling to extract Git histories, but the overhead of cross-repo versioning makes this a last resort.

## ADR-002: Backend Language Selection (Golang)
**Status:** Accepted
**Context:** The Telemetry and Geofence services must handle tens of thousands of concurrent WebSocket and HTTP connections with minimal latency and memory overhead.
**Problem:** Which language optimizes for high-throughput I/O and low resource consumption?
**Options Considered:** Java (Spring), Node.js (Express/Nest), Rust, Golang.
**Decision:** Golang for high-throughput services; Python for ML/Prediction services.
**Consequences:**
*   **Pros:** Go’s goroutines perfectly map to our connection-per-user model. Binary compilation simplifies Docker images. Fast compile times.
*   **Cons:** Verbose error handling. Lacks the rich ecosystem of Java/Python for certain enterprise patterns.
*   **Performance Implications:** ~10x lower memory footprint than Java for equivalent I/O bound workloads.
*   **Developer Experience:** Steep learning curve for engineers coming from OOP backgrounds, but highly performant once mastered.

## ADR-003: Frontend Framework (React)
**Status:** Accepted
**Context:** Building the Fleet Dashboard, Admin Panel, and Marketing Website.
**Problem:** Selecting a UI framework that balances ecosystem size, hireability, and performance.
**Options Considered:** Vue.js, Angular, React, Svelte.
**Decision:** React (with TypeScript).
**Consequences:**
*   **Pros:** Largest talent pool in India. Massive component library ecosystem. Excellent TypeScript support.
*   **Cons:** React Server Components add complexity. Bundle size can bloat if not carefully code-split.
*   **Maintenance Impact:** High. Frequent major version upgrades, but well-supported by the community.

## ADR-004: Primary Database (PostgreSQL + PostGIS)
**Status:** Accepted
**Context:** The system requires ACID compliance for financial/user data and complex geospatial queries (e.g., "find all stations within 5km").
**Problem:** NoSQL databases (MongoDB) lack robust geospatial indexing; specialized spatial DBs lack ACID.
**Options Considered:** MongoDB, MySQL + PostGIS, PostgreSQL + PostGIS.
**Decision:** PostgreSQL with the PostGIS extension.
**Consequences:**
*   **Pros:** `ST_DWithin` and GiST indexes solve the nearby-station problem natively. Strict data integrity for fleet billing.
*   **Cons:** Vertical scaling limits compared to NoSQL.
*   **Scalability Impact:** Sufficient for V1-V3. Will require Citus (distributed Postgres) for V4+ horizontal scaling.
*   **Migration Strategy:** If migrated to Citus, the application code requires zero changes as Citus is a Postgres extension.

## ADR-005: Time-Series Database (TimescaleDB)
**Status:** Accepted
**Context:** GPS pings arrive at ~17M/day. Standard Postgres tables will degrade rapidly due to bloat and slow index updates on time-ordered data.
**Problem:** How to store high-volume, time-ordered telemetry data efficiently?
**Options Considered:** InfluxDB, Cassandra, TimescaleDB, Custom Postgres partitioning.
**Decision:** TimescaleDB.
**Consequences:**
*   **Pros:** Native Postgres compatibility (reuse existing DBA skills). Automatic partitioning (hypertables). Superior compression algorithms (Gorilla compression for floats).
*   **Cons:** Requires specific query patterns (e.g., `time` must be in WHERE clauses).
*   **Cost Implications:** 90%+ storage reduction compared to raw Postgres due to native compression.

## ADR-006: Analytics Database (ClickHouse)
**Status:** Accepted
**Context:** Fleet managers need to run complex aggregations (e.g., "average downtime by station, grouped by hour, for the last 6 months") without impacting transactional DB performance.
**Problem:** OLTP databases fail at large-scale OLAP queries.
**Options Considered:** Apache Druid, Snowflake, ClickHouse, Elasticsearch.
**Decision:** ClickHouse (Self-hosted).
**Consequences:**
*   **Pros:** Blazing fast columnar aggregation (queries in milliseconds on billions of rows). Extremely cost-effective on commodity hardware.
*   **Cons:** No updates/deletes (immutable insert-only architecture). Requires strict data pipeline design.
*   **Maintenance Impact:** Requires dedicated DBA expertise in columnar databases.

## ADR-007: Caching Layer (Redis Cluster)
**Status:** Accepted
**Context:** The Prediction Service must return results in <2s. Google Maps API calls are expensive. Live queue states change every second.
**Problem:** Need a sub-millisecond data store for spatial caches, session states, and pub/sub.
**Options Considered:** Memcached, KeyDB, Redis.
**Decision:** Redis Cluster.
**Consequences:**
*   **Pros:** Versatile (Cache, Pub/Sub, Geospatial commands). Native cluster support for high availability.
*   **Cons:** Memory is expensive.
*   **Performance Implications:** Eliminates 90% of Google Maps API costs via spatial grid caching.

## ADR-008: Message Broker (Apache Kafka)
**Status:** Accepted
**Context:** GPS telemetry is a high-volume, append-only log. Downstream services (Geofence, ML training) consume at different speeds.
**Problem:** How to decouple ingestion from processing and enable data replay for ML?
**Options Considered:** RabbitMQ, AWS Kinesis, Apache Pulsar, Apache Kafka.
**Decision:** Apache Kafka (MSK/Confluent).
**Consequences:**
*   **Pros:** Extreme durability. Ability to rewind consumers to retrain ML models on historical data. High throughput.
*   **Cons:** High operational complexity. Hard to manage topic compaction and partition rebalancing.
*   **Migration Strategy:** If Kafka becomes too expensive to maintain, we can downgrade to AWS Kinesis, but we lose the replay capability, which is critical for our ML flywheel.

## ADR-009: Real-Time Push (WebSockets & Redis Pub/Sub)
**Status:** Accepted
**Context:** Mobile users looking at the map need live queue updates (< 1s latency).
**Problem:** How to efficiently push updates to 100k concurrent mobile connections?
**Options Considered:** Server-Sent Events (SSE), Long Polling, WebSockets via Kafka direct.
**Decision:** WebSockets backed by Redis Pub/Sub.
**Consequences:**
*   **Pros:** Full-duplex communication. Redis Pub/Sub avoids tying heavy WebSocket state to the Kafka cluster.
*   **Cons:** Stateful connections make horizontal scaling harder (requires sticky sessions or Redis-backed connection registries).
*   **Security Implications:** Must authenticate the WS connection on handshake and validate subscription channels.

## ADR-010: Maps & Routing (Google Maps Platform)
**Status:** Accepted
**Context:** V1 requires best-in-class routing data in India. Building proprietary routing is impossible.
**Problem:** Which map provider offers the best balance of data quality and cost?
**Options Considered:** Mappls (MapMyIndia), OpenStreetMap, Google Maps.
**Decision:** Google Maps Distance Matrix API for server, Google Maps SDK for client.
**Consequences:**
*   **Pros:** Unmatched routing accuracy and traffic data in India.
*   **Cons:** High cost per API call ($5 per 1000 requests).
*   **Cost Implications:** Without the spatial grid caching layer (ADR-021), this decision would bankrupt the company. With caching, costs are reduced by 90%.

## ADR-011: Authentication Wrapper (Firebase Auth)
**Status:** Accepted
**Context:** Implementing telecom OTP delivery in India is notoriously unreliable due to DND filters and carrier-specific APIs.
**Problem:** How to achieve high OTP delivery rates without building carrier integrations?
**Options Considered:** Twilio/Msg91 direct, Auth0, Firebase Auth.
**Decision:** Firebase Authentication.
**Consequences:**
*   **Pros:** Handles OTP logic, carrier fallbacks, and Google/Apple Sign-in natively. Zero backend code for auth flows.
*   **Cons:** Vendor lock-in risk.
*   **Migration Strategy:** We do not use Firebase's session management. We only use it to verify the OTP, then mint our own custom JWT. If Firebase is dropped, we only need to replace the OTP delivery mechanism, not the backend auth system.

## ADR-012: Authorization Model (JWT & RBAC)
**Status:** Accepted
**Context:** The system has multiple actor types (Free User, Premium User, Driver, Fleet Manager, Admin) with distinct permissions.
**Problem:** How to enforce access control across mobile, web, and internal microservices?
**Options Considered:** Session-based (Cookies), OAuth2 Resource Server, Custom JWT with RBAC claims.
**Decision:** Custom JWT containing `role_id` and `scopes`. Validated at the API Gateway.
**Consequences:**
*   **Pros:** Stateless authorization (no DB lookup on every request). Easy to propagate auth across Go and Python microservices.
*   **Cons:** Cannot instantly revoke a token without a Redis blocklist.
*   **Security Implications:** Short-lived access tokens (15 mins) mitigate the revocation risk.

## ADR-013: Containerization (Docker)
**Status:** Accepted
**Context:** Multiple languages (Go, Python, Node) need a unified deployment artifact.
**Problem:** Standardizing environments across local dev and production.
**Options Considered:** Bare metal, Podman, Docker.
**Decision:** Docker.
**Consequences:**
*   **Pros:** Industry standard. Seamless integration with Kubernetes and CI/CD.
*   **Cons:** Slight overhead compared to bare metal (negligible for this workload).

## ADR-014: Orchestration (Kubernetes)
**Status:** Accepted
**Context:** Traffic spikes during morning/evening commutes require rapid, automated scaling.
**Problem:** How to manage container lifecycle, scaling, and networking?
**Options Considered:** AWS ECS, Docker Swarm, Kubernetes.
**Decision:** Kubernetes (EKS/GKE).
**Consequences:**
*   **Pros:** Auto-scaling (HPA). Self-healing. Massive ecosystem support.
*   **Cons:** High operational complexity.
*   **Cost Implications:** Requires dedicated DevOps/SRE headcount to manage control plane and node groups efficiently.

## ADR-015: Infrastructure as Code (Terraform)
**Status:** Accepted
**Context:** Cloud resources (VPCs, Databases, Kafka clusters) must be version-controlled and repeatable.
**Problem:** How to provision infrastructure?
**Options Considered:** Pulumi, AWS CDK, Terraform.
**Decision:** Terraform.
**Consequences:**
*   **Pros:** Declarative. Cloud agnostic. Huge community module library.
*   **Cons:** State file management is a liability if corrupted.
*   **Maintenance Impact:** Requires strict branch protection and locked-down state backends (S3 + DynamoDB).

## ADR-016: CI/CD Pipeline (GitHub Actions + ArgoCD)
**Status:** Accepted
**Context:** Need automated testing, building, and deployment on every pull request.
**Problem:** Choosing between SaaS CI/CD and GitOps Kubernetes deployment.
**Options Considered:** Jenkins, GitLab CI, GitHub Actions + ArgoCD.
**Decision:** GitHub Actions for CI, ArgoCD for CD (GitOps).
**Consequences:**
*   **Pros:** GitHub Actions has excellent native runner performance. ArgoCD ensures the K8s cluster state exactly matches the Git repo (immutable infrastructure).
*   **Cons:** Split system can be harder to debug for junior engineers.
*   **Security Implications:** ArgoCD service account must have strictly scoped RBAC within K8s to prevent privilege escalation.

## ADR-017: Observability (OpenTelemetry + Prometheus + Grafana)
**Status:** Accepted
**Context:** Microservices obscure where latency bottlenecks occur.
**Problem:** Unified tracing, metrics, and logging across Go, Python, and Node services.
**Options Considered:** Datadog APM, New Relic, Open-source stack.
**Decision:** OpenTelemetry instrumentation exporting to Prometheus (metrics), Loki (logs), and Jaeger/Tempo (traces), visualized in Grafana.
**Consequences:**
*   **Pros:** No vendor lock-in. Standardized instrumentation.
*   **Cons:** High engineering overhead to set up and maintain compared to SaaS alternatives like Datadog.

## ADR-018: ML Pipeline (MLflow + XGBoost)
**Status:** Accepted
**Context:** Need to predict queue times based on tabular features (time-of-day, live count, historical average).
**Problem:** Which ML framework and algorithm fit tabular time-series prediction?
**Options Considered:** TensorFlow/PyTorch (Deep Learning), ARIMA (Statistical), XGBoost + MLflow.
**Decision:** XGBoost for modeling, MLflow for experiment tracking and deployment.
**Consequences:**
*   **Pros:** XGBoost is vastly superior for structured/tabular data than neural networks. Low compute cost for inference (CPU only). MLflow standardizes model versioning.
*   **Cons:** XGBoost requires manual feature engineering compared to DL.

## ADR-019: Prediction Engine Architecture (Hybrid Heuristic-ML)
**Status:** Accepted
**Context:** ML models fail during the "cold start" phase when a new city launches with no historical data.
**Problem:** How to provide predictions from Day 1 while evolving to ML?
**Options Considered:** ML-Only (with synthetic data), Heuristic-Only (static rules), Hybrid.
**Decision:** Hybrid. Start with heuristics (capacity / average service rate), overlay ML predictions as data matures, fallback to heuristics if ML endpoint fails.
**Consequences:**
*   **Pros:** Solves cold start. Highly resilient (graceful degradation).
*   **Cons:** Two codepaths to maintain.
*   **Scalability Impact:** Heuristic path is O(1). ML path requires network hop to inference server.

## ADR-020: Geofencing (Hybrid Client-Server)
**Status:** Accepted
**Context:** OS-level geofences (iOS/Android) are highly battery efficient but inaccurate (100m radius). Server-side calculation is accurate but requires continuous GPS polling (kills battery).
**Problem:** How to detect station entry/exit accurately without draining battery?
**Options Considered:** OS Geofencing only, Server-side polling only, Hybrid.
**Decision:** Hybrid. OS geofence at 500m wakes the app. App switches to high-frequency polling (1 ping/2s). Server calculates precise distance to nozzle (<15m).
**Consequences:**
*   **Pros:** Achieves <60 second prediction accuracy while keeping battery drain <3%.
*   **Cons:** Complex mobile state machine management.
*   **Developer Experience:** Requires deep native platform expertise (Swift/Kotlin).

## ADR-021: Spatial Caching Strategy (Grid-Based)
**Status:** Accepted
**Context:** Google Maps API limits and costs ($5/1k calls) make querying routing for every user request financially unviable at scale.
**Problem:** How to reduce Google Maps API calls?
**Options Considered:** Simple Redis cache (origin-dest key), Spatial Grid caching.
**Decision:** Spatial Grid Caching. Divide map into 500m x 500m squares. Cache the routing time from Grid A to Station B.
**Consequences:**
*   **Pros:** Reduces API costs by ~90%. User A's query benefits User B if they are in the same grid.
*   **Cons:** Slight reduction in routing accuracy (assumes traffic is identical across the 500m grid).
*   **Cost Implications:** Saves tens of thousands of dollars monthly.

## ADR-022: Security & Privacy (Edge-Level Anonymization)
**Status:** Accepted
**Context:** India's DPDP Act requires strict handling of personal data. Location data is highly sensitive.
**Problem:** How to utilize location data for predictions without risking PII exposure?
**Options Considered:** Encrypt PII in DB, Store PII and location together with strict access controls, Edge-level hashing.
**Decision:** Edge-level Hashing. Mobile app hashes the User ID (using SHA-256 + salt) before sending any telemetry. Backend TimescaleDB *never* sees a User ID, only `user_hash`.
**Consequences:**
*   **Pros:** Even if the analytical database is dumped or breached, location traces cannot be mapped back to a person without the salt (stored separately in Vault).
*   **Cons:** Makes customer support harder (cannot easily look up a user's raw GPS traces to debug their issue).

## ADR-023: API Versioning (URL Path)
**Status:** Accepted
**Context:** Mobile apps live in the wild for years. Breaking changes must not crash older versions.
**Problem:** How to version the API?
**Options Considered:** Header versioning (`API-Version: 2`), Query param (`?v=2`), URL Path (`/v2/`).
**Decision:** URL Path (`/v1/stations`, `/v2/stations`).
**Consequences:**
*   **Pros:** Extremely obvious to developers and API consumers. Easy to route in API Gateways (Kong/APISIX).
*   **Cons:** Code duplication in the short term if v1 and v2 need simultaneous development.

## ADR-024: Feature Flags (LaunchDarkly / Unleash)
**Status:** Accepted
**Context:** Rolling out the ML prediction engine and new UI elements carries high risk. We need to decouple deployment from release.
**Problem:** How to safely roll out features to subsets of users?
**Options Considered:** Config files, Homegrown DB flags, LaunchDarkly/Unleash.
**Decision:** Unleash (self-hosted) for engineering flags, LaunchDarkly (SaaS) for business/product flags.
**Consequences:**
*   **Pros:** Instant kill switches. A/B testing capability. Canary deployments by user ID.
*   **Cons:** Adds a network dependency to every feature check (mitigated by local fallback caching).

## ADR-025: Deployment Strategy (Canary)
**Status:** Accepted
**Context:** A bad deployment to the Prediction Service could result in wildly wrong queue times for all users.
**Problem:** How to roll out new versions of critical microservices?
**Options Considered:** Big Bang, Blue/Green, Canary.
**Decision:** Canary Deployments (via ArgoCD Rollouts). Route 5% -> 25% -> 100% of traffic incrementally.
**Consequences:**
*   **Pros:** Limits blast radius of bugs. Allows observation of p99 latency under real load before full promotion.
*   **Cons:** Requires sticky sessions or intelligent header-based routing at the Ingress controller.

## ADR-026: Testing Strategy (Testcontainers + k6)
**Status:** Accepted
**Context:** Mocking databases leads to false positives in integration tests. Load testing needs to simulate real Kafka/Redis behavior.
**Problem:** How to test integrations reliably and cheaply?
**Options Considered:** Docker Compose for tests, Testcontainers, AWS ephemeral DBs.
**Decision:** Testcontainers for integration tests (spins up real Postgres/Kafka containers in CI). k6 for load testing.
**Consequences:**
*   **Pros:** Highest fidelity integration tests. Tests use the exact same Docker images as production.
*   **Cons:** Slower CI pipeline (takes ~30s to spin up containers per test suite).

## ADR-027: Mobile Architecture (Native iOS/Android)
**Status:** Accepted
**Context:** The core differentiator relies on background battery-efficient GPS tracking and precise geofencing.
**Problem:** Native vs. Cross-Platform (Flutter/React Native).
**Options Considered:** React Native, Flutter, Kotlin/Swift Native.
**Decision:** 100% Native (Kotlin for Android, Swift for iOS).
**Consequences:**
*   **Pros:** Direct access to OS-level geofencing APIs without bridge latency. Ultimate battery optimization. Best map rendering performance.
*   **Cons:** Double the engineering effort for feature development.
*   **Migration Strategy:** Not applicable. The product's success hinges on battery/tracking, making cross-platform an unacceptable technical debt risk.

## ADR-028: Future-Proofing EV Support (Abstract Fuel Providers)
**Status:** Accepted
**Context:** The PRD dictates expansion into EV charging. EV data models (kWh, connector types, OCPP protocols) differ entirely from CNG.
**Problem:** How to add EV support without rewriting the backend?
**Options Considered:** Separate EV microservices, Abstract interfaces in current services.
**Decision:** Domain-Driven Design. Refactor `Station` and `Prediction` entities to use polymorphic `FuelProvider` interfaces.
**Consequences:**
*   **Pros:** Adding EV means adding a new implementation of the `FuelProvider` interface (e.g., `OCPPProvider`) and a new `Vehicle` type, without touching core routing or queue logic.
*   **Cons:** Slight over-engineering for V1 (when we only have CNG), but essential for V2 timeline.

## ADR-029: Future-Proofing Fleet Support (Multi-Tenant RBAC)
**Status:** Accepted
**Context:** B2B Fleet managers must only see data for their specific company.
**Problem:** Database isolation strategy for multi-tenancy.
**Options Considered:** Separate databases per fleet, Shared database with `fleet_id` column.
**Decision:** Shared database with `fleet_id` column (Logical Isolation) enforced at the ORM/Query level.
**Consequences:**
*   **Pros:** Massively cheaper and easier to manage than provisioning DB instances per customer.
*   **Cons:** High risk of data leakage if a developer forgets a `WHERE fleet_id = X` clause.
*   **Security Implications:** Requires strict Postgres Row-Level Security (RLS) policies as a secondary safety net, and automated CI linting to prevent unscoped queries on fleet tables.