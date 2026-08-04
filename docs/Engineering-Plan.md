# PHASE 5 — ENGINEERING EXECUTION PLAN

**Document Owner:** VP of Engineering
**Framework:** Agile/Scrum (2-week sprints)
**Target Velocity:** 3 Squads (Mobile, Backend Platform, Data/ML) — ~60 Story Points/Sprint

---

## Deliverable 1 & 2 — Milestones Definition

### Milestone 1: Foundation & Infrastructure
* **Objective:** Establish CI/CD, cloud infrastructure, and base repository structure.
* **Features:** Terraform modules for EKS, RDS, Kafka, Redis; GitHub Actions pipelines; Docker base images; ArgoCD setup.
* **Dependencies:** Cloud accounts, domain names.
* **Complexity:** Medium.
* **Acceptance Criteria:** An empty health-check API deploys to staging via a merge to the `main` branch without manual intervention.
* **Testing Strategy:** Infrastructure smoke tests (Terraform validate, plan).
* **Deployment Strategy:** Blue/Green via ArgoCD.
* **Rollback Strategy:** `git revert` on the deployment commit triggers ArgoCD to roll back to the previous healthy manifest.

### Milestone 2: Identity & Auth
* **Objective:** Secure user onboarding and device management.
* **Features:** Firebase Auth integration, custom JWT generation, OTP flow, session management, refresh token rotation, device registration.
* **Dependencies:** M1.
* **Complexity:** Medium.
* **Acceptance Criteria:** A user can sign up with a phone number, receive an OTP, log in, receive a JWT, and hit a protected `/me` endpoint.
* **Testing Strategy:** Contract testing between mobile and backend. Security unit tests for JWT expiry and rotation.
* **Deployment Strategy:** Standard CI/CD.
* **Rollback Strategy:** Feature flag toggle to reject new JWTs and force re-login if a critical auth bug is found.

### Milestone 3: Station Data & Map UI
* **Objective:** Display fuel stations on a map with basic metadata.
* **Features:** PostGIS spatial queries, Station Service CRUD, Admin seed data scripts, Mobile Map SDK integration, custom clustered pins, bottom sheet UI.
* **Dependencies:** M2.
* **Complexity:** High (Geospatial math + Native Mobile UI).
* **Acceptance Criteria:** User opens map, sees 50 stations within 5km, zooms in, clusters break apart, taps a pin to see station name and nozzle count.
* **Testing Strategy:** Integration tests for `ST_DWithin` bounds. Visual regression tests on mobile map snapshots.
* **Deployment Strategy:** Canary release (10% of users) to monitor map rendering crash rates.
* **Rollback Strategy:** Kill switch on the map tile server/Pin renderer; fallback to simple list view.

### Milestone 4: Heuristic Prediction Engine V1
* **Objective:** Calculate Total Trip Time (TTT) using static heuristics (no live GPS yet).
* **Features:** Google Maps Distance Matrix API integration, spatial grid caching (Location Service), historical baseline calculation, Prediction Service API, Prediction Card UI components.
* **Dependencies:** M3.
* **Complexity:** Very High (Core IP, complex caching logic).
* **Acceptance Criteria:** User queries 5 stations. System returns Drive Time + Historical Queue Time + Refuel Time. Google API calls are <10% of theoretical max due to caching.
* **Testing Strategy:** Extensive unit tests for spatial grid cache hits/misses. Mock Google API to test failure fallbacks.
* **Deployment Strategy:** Standard CI/CD.
* **Rollback Strategy:** If caching fails, circuit breaker opens, and system falls back to direct Google API calls (accepting higher cost temporarily to maintain uptime).

### Milestone 5: The Flywheel — GPS Telemetry & Geofencing
* **Objective:** Ingest real-time location data to calculate actual dwell times.
* **Features:** High-frequency background GPS polling (native), Telemetry Ingestion Service (Go), Kafka `gps.raw.pings` topic, Geofence Processor (spatial math), Visit Aggregator state machine, TimescaleDB hypertables.
* **Dependencies:** M3, M4.
* **Complexity:** Very High (High-throughput systems, battery optimization, state machines).
* **Acceptance Criteria:** A test device drives to a station, stays 10 mins, and leaves. 15 mins later, the `visits` table contains a record with `actual_queue_secs` within ±1 min of reality. Battery drain < 3%.
* **Testing Strategy:** Load testing Kafka with 10k pings/sec. Physical device testing in a parking lot for battery drain and geofence accuracy.
* **Deployment Strategy:** Shadow mode initially (ingest data, but don't expose it to predictions). Then dark launch to 1% of users.
* **Rollback Strategy:** Stop consuming the Kafka topic in the Geofence Processor. Mobile app falls back to OS-standard deferred location checks.

### Milestone 6: Live Predictions & Consumer App V1
* **Objective:** Replace historical heuristics with live queue data and polish the consumer app for launch.
* **Features:** Live queue state in Redis, hybrid prediction logic, WebSocket server for real-time map updates, Favorites, explicit Feedback flow, Notifications, Dark Mode, Offline cached views.
* **Dependencies:** M5.
* **Complexity:** High.
* **Acceptance Criteria:** App accurately reflects a sudden 15-minute spike in queue length within 90 seconds. User can favorite a station and receive a push notification if its queue exceeds 30 mins.
* **Testing Strategy:** E2E tests simulating a user opening app, viewing predictions, backgrounding, navigating, and receiving feedback prompt.
* **Deployment Strategy:** Phased rollout (1% -> 10% -> 50% -> 100%) monitoring prediction MAE (Mean Absolute Error) at each step.
* **Rollback Strategy:** Feature flag to revert Prediction Service from `HYBRID` to `HISTORICAL_ONLY` mode.

### Milestone 7: Admin Operations Dashboard
* **Objective:** Enable internal teams to manage stations and monitor system health.
* **Features:** React web app, Station CRUD UI, User moderation, Prediction Accuracy dashboard (Scatter plot), Audit log viewer, Feature flag management.
* **Dependencies:** M4, M6.
* **Complexity:** Medium.
* **Acceptance Criteria:** Support agent can log in, deactivate a station, and see it disappear from the mobile app within 60 seconds.
* **Testing Strategy:** Standard web unit/integration testing. Cypress E2E for critical flows.
* **Deployment Strategy:** Standard web CI/CD.
* **Rollback Strategy:** Web app rollback via ArgoCD.

### Milestone 8: B2B Fleet Intelligence
* **Objective:** Launch the paid tier.
* **Features:** Fleet account onboarding, API Key generation, Fleet Driver linking, RBAC (Fleet Manager role), Analytics aggregation pipeline (ClickHouse), Fleet Dashboard web UI, report exports (CSV).
* **Dependencies:** M2, M6.
* **Complexity:** High (Multi-tenant data isolation, complex aggregations).
* **Acceptance Criteria:** Fleet manager logs in, sees 50 drivers, views a chart showing 100 cumulative hours lost to queues last week, and exports the data.
* **Testing Strategy:** Strict tenant isolation tests (Fleet A cannot see Fleet B's data). Contract testing for B2B API.
* **Deployment Strategy:** Standard web CI/CD.
* **Rollback Strategy:** Disable B2B login route at the API Gateway.

### Milestone 9: ML Upgrade & Advanced AI
* **Objective:** Improve prediction accuracy using machine learning.
* **Features:** MLflow tracking, XGBoost model training pipeline, Feature Store (Redis), model deployment endpoint, A/B testing framework for models.
* **Dependencies:** M6 (needs rich live data).
* **Complexity:** Very High.
* **Acceptance Criteria:** ML model runs in shadow mode for 2 weeks. MAE is proven to be 15% better than the heuristic model. Model is promoted to primary via feature flag.
* **Testing Strategy:** Data science validation in Jupyter notebooks. Shadow mode A/B testing in production.
* **Deployment Strategy:** Canary ML endpoint. 10% of prediction traffic routed to new model.
* **Rollback Strategy:** Toggle traffic back to 100% heuristic model if ML MAE degrades.

### Milestone 10: Scale, EV Expansion & Multi-Region
* **Objective:** Prepare architecture for 10M users and new fuel types.
* **Features:** EV charger integration (OCPP protocol), Citus (distributed Postgres) migration, multi-region Kafka, S3 data lake archiving.
* **Dependencies:** M9.
* **Complexity:** Very High.
* **Acceptance Criteria:** Database handles 100k writes/sec without locking. EV charger status updates reflect in <5 secs.
* **Deployment Strategy:** Blue/Green multi-region DNS failover.
* **Rollback Strategy:** Regional failback via Route53 health checks.

---

## Deliverable 3 — Engineering Task Breakdown (Example: M5 GPS & Geofencing)

* **Mobile: Implement Adaptive Location Manager**
* **Mobile: Build OS-Level Geofence Registration Service**
* **Mobile: Create Local SQLite Telemetry Buffer**
* **Backend: Setup Kafka `gps.raw.pings` Topic (50 partitions)**
* **Backend: Build Telemetry Ingestion Service (Go)**
* **Backend: Implement Telemetry Auth & Anti-Spoof Validation**
* **Backend: Build Geofence Processor State Machine (Enter/Exit/Dwell)**
* **Backend: Implement Haversine Spatial Math for Nozzle Detection**
* **Data: Create TimescaleDB `gps_pings` Hypertable**
* **Data: Create TimescaleDB `visits` Hypertable**
* **Data: Build Visit Aggregator Service (Kafka Consumer)**

---

## Deliverable 4 — GitHub Issues Template

**Issue Title:** `[Backend] Implement Anti-Spoof Validation in Telemetry Service`

**Description:**
The Telemetry Ingestion Service must validate incoming GPS pings to prevent malicious actors from injecting fake queue data. We need to implement physics-based anomaly detection.

**Acceptance Criteria:**
1. Service calculates velocity vector between current and previous ping (using `user_hash`).
2. If velocity > 100 m/s (360 km/h), the ping is dropped.
3. If ping timestamp is > 60 seconds in the past or future, the ping is dropped.
4. Dropped pings are logged to Datadog with a `SPOOF_DETECTED` tag (no PII).
5. Unit tests cover edge cases (exactly 100 m/s, negative time delta).

**Priority:** P0
**Labels:** `backend`, `security`, `milestone-5`, `data-pipeline`
**Dependencies:** `#124` (Kafka Topic Setup)
**Story Points:** 5

---

## Deliverable 5 — GitHub Milestones Mapping

* **M1: Foundation & Infra** (Issues #1 - #15)
* **M2: Identity & Auth** (Issues #16 - #30)
* **M3: Station Data & Map** (Issues #31 - #50)
* **M4: Heuristic Engine V1** (Issues #51 - #70)
* **M5: GPS Telemetry** (Issues #71 - #95)
* **M6: Consumer V1 Launch** (Issues #96 - #120)
* **M7: Admin Dashboard** (Issues #121 - #140)
* **M8: B2B Fleet** (Issues #141 - #160)
* **M9: ML Upgrade** (Issues #161 - #175)
* **M10: Scale & EV** (Issues #176 - #200)

---

## Deliverable 6 — Sprint Planning (16 Sprints)

* **Sprint 1-2 (M1 & M2):** Focus on infra and auth. No UI yet. Backend is deployable.
* **Sprint 3-4 (M3):** Mobile squad integrates maps. Backend delivers Station Service. App shows static pins.
* **Sprint 5-6 (M4):** Critical path. Backend builds caching and heuristics. Mobile builds Prediction Cards. App now shows *calculated* times.
* **Sprint 7-8 (M5):** Data squad builds Kafka pipeline. Mobile squad fights battery drain. Backend focuses on Go concurrency.
* **Sprint 9-10 (M6):** Consumer polish. WebSockets, Favorites, Feedback. **Release Candidate 1 (RC1)**.
* **Sprint 11-12 (M7):** Web squad builds Admin dashboard in parallel to Mobile fixing RC1 bugs. **Public App Launch.**
* **Sprint 13-14 (M8):** Web squad builds Fleet dashboard. Backend implements RBAC and Stripe integration.
* **Sprint 15-16 (M9):** Data science team trains model on 2 months of live data. Backend integrates ML endpoint.

---

## Deliverable 7 — Testing Plan

* **Unit Testing:** Jest (React), Go testing package (Backend), XCTest/JUnit (Mobile). Target: >80% coverage. Run on every PR.
* **Integration Testing:** Testcontainers (Postgres, Redis, Kafka). Ensures SQL queries and Kafka consumers work with real dependencies.
* **E2E Testing:** Maestro (Mobile) for critical user flows (Open app -> View prediction -> Navigate). Cypress (Web) for Admin/Fleet.
* **Performance Testing:** `k6` scripts simulating 10k concurrent users hitting `/predictions/batch`. Target: p99 latency < 500ms.
* **Security Testing:** OWASP ZAP automated scans on staging weekly. Annual third-party pen test.
* **Load Testing (Data):** Custom Go script pushing 50,000 fake GPS pings/sec to Kafka to ensure no partition bottleneck.
* **Battery Testing:** Physical devices connected to Xcode Instruments / Android Profiler. Drive a 2-hour route. App must use < 4% battery.
* **GPS Accuracy Testing:** "Drive the loop" test. Engineer drives to 5 specific stations, notes exact physical times. Compares to system-recorded times. Delta must be < 60 seconds.

---

## Deliverable 8 — Definition of Done (DoD)

A ticket is only moved to "Done" when:
1. **Coding:** Code is peer-reviewed and approved by 2 senior engineers. Passes all linting (ESLint, GolangCI-Lint).
2. **Testing:** Unit and integration tests written and passing. No decrease in overall code coverage.
3. **Documentation:** ADR (Architecture Decision Record) written for significant changes. OpenAPI spec updated if API changed. README updated if infra changed.
4. **Deployment:** Code is merged to `main`, successfully builds a Docker image, and deploys to the `staging` environment via ArgoCD.
5. **Verification:** QA/Engineer manually verifies the acceptance criteria on `staging` (or via E2E bot).
6. **Approval:** Product Manager reviews the staging deployment and approves for Production.

---

## Deliverable 9 — Risk Register

| Risk | Category | Probability | Impact | Mitigation Strategy |
| :--- | :--- | :--- | :--- | :--- |
| **Google Maps API Cost Explosion** | Maps | High | High | Aggressive spatial grid caching (M4). Strict per-user rate limits. Kill switch to fallback to Haversine distance. |
| **Excessive Battery Drain** | GPS | High | Critical (Uninstalls) | M5 is dedicated entirely to solving this. Use OS deferred location. High-frequency polling *only* inside 500m radius. |
| **Kafka Bottleneck on Pings** | Infra | Medium | High | Partition by `city_id` and `user_hash`. Scale consumer groups horizontally. Monitor consumer lag aggressively. |
| **Cold Start Prediction Inaccuracy** | Prediction | High | Medium | Transparent UI ("Low data" badges). Default to heuristic model until 100 visits recorded at a station. |
| **OS Restrictions on Background GPS** | Tech | Medium | High | Strict adherence to Apple/Android background location guidelines. Fallback to foreground-only tracking if permissions denied. |
| **Data Privacy Regulation Shift** | Security | Low | Critical | Hash all PII at the edge (mobile) before sending to backend. Store only `user_hash` in analytical DBs. Legal team review. |

---

## Deliverable 10 — Project Timeline (Gantt Representation)

```text
Q1 (Months 1-3): Foundation & Core Engine
[============================] M1: Foundation & Infra
   [==========================] M2: Auth
      [========================] M3: Station Data & Maps
         [=====================] M4: Heuristic Engine V1 (CRITICAL PATH)

Q2 (Months 4-6): The Flywheel & Launch
            [========================] M5: GPS Telemetry & Geofencing (CRITICAL PATH)
               [=====================] M6: Consumer App V1 Polish
                  [==================] M7: Admin Dashboard (Parallel Track)
                                          ^^ PUBLIC APP LAUNCH ^^

Q3 (Months 7-9): Monetization & Intelligence
                     [====================] M8: B2B Fleet Dashboard
                        [==================] M9: ML Model Upgrade
                           [===============] M10 Prep: Multi-tenant DB tuning

Q4 (Months 10-12): Scale & Expansion
                              [======] M10: EV Integration & Scale
```

**Critical Path Analysis:**
The critical path to launch is **M1 -> M2 -> M3 -> M4 -> M5 -> M6**.
*Why?* You cannot build the GPS pipeline (M5) without stations (M3) and a prediction engine to feed (M4). You cannot launch (M6) without the live data from M5. 
*Parallelism:* The Web/Admin/Fleet tracks (M7, M8) can be built entirely in parallel by a separate web squad while the mobile/data squads finish M5 and M6, as they rely only on M2 (Auth) and M3 (Station Data).