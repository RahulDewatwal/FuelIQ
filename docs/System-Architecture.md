# PHASE 2 — SYSTEM ARCHITECTURE & TECHNICAL DESIGN
**Product:** FuelIQ 
**Document Type:** Technical Architecture Design Document (ADD)
**Author:** Principal Software Architect
**Target Audience:** Senior Engineers, DevOps, Data Scientists, Engineering Managers

---

## Deliverable 1: High-Level Architecture Diagram

```text
[ Mobile App (iOS/Android) ]          [ Fleet Dashboard (React) ]       [ Admin Dashboard (React) ]
            |                                      |                                   |
            v                                      v                                   v
    +-------------------+                  +-------------------+                 +-------------------+
    | API Gateway       |                  | API Gateway       |                 | API Gateway       |
    | (Kong / APISIX)   |                  | (Kong / APISIX)   |                 | (Kong / APISIX)   |
    +---------+---------+                  +---------+---------+                 +---------+---------+
              |                                      |                                   |
              +--------------------------------------+-----------------------------------+
                                                             |
     +-------------------------------------------------------+-------------------------------------------------------+
     |                                                       |                                                       |
     v                                                       v                                                       v
+-----------------+                                  +-----------------+                                     +-----------------+
| Auth Service    |                                  | Station Service |                                     | Fleet Service   |
| (JWT/OAuth)     |                                  | (CRUD, Search)  |                                     | (B2B Logic)     |
+-----------------+                                  +--------+--------+                                     +-----------------+
                                                             |
                                                             v
                                                   +-------------------+
                                                   | Prediction Service|
                                                   | (Core Algorithm)  |
                                                   +--------+----------+
                                                            |
     +------------------------------------------------------+------------------------------------------------------+
     |                                                      |                                                      |
     v                                                      v                                                      v
+-----------------+                                  +-----------------+                                     +-----------------+
| Location Service|                                  | Cache Layer     |                                     | Notification Svc|
| (Routing Proxy) |                                  | (Redis Cluster) |                                     | (FCM/APNS)      |
+-----------------+                                  +-----------------+                                     +-----------------+
     ^                                                      ^                                                      ^
     |                                                      |                                                      |
     +------------------------------------------------------+------------------------------------------------------+
                                                            |
                                                            v
                                                  +-------------------+
                                                  | Message Broker    |
                                                  | (Apache Kafka)    |
                                                  +--------+----------+
                                                           |
     +-----------------------------------------------------+-----------------------------------------------------+
     |                                                     |                                                     |
     v                                                     v                                                     v
+-----------------+                                  +-----------------+                                     +-----------------+
| Telemetry Inj.  |                                  | Geofence Proc.  |                                     | Visit Aggregator|
| (High Throughput)|                                  | (Spatial Math)  |                                     | (Dwell Time)    |
+-----------------+                                  +-----------------+                                     +-----------------+
     |                                                     |                                                     |
     +-----------------------------------------------------+-----------------------------------------------------+
                                                           |
                                                           v
                                                  +-------------------+
                                                  | Analytics DB      |
                                                  | (ClickHouse)      |
                                                  +-------------------+
                                                           ^
                                                           |
                                                  +--------+----------+
                                                  | Time-Series DB    |
                                                  | (TimescaleDB)     |
                                                  +-------------------+
                                                           ^
                                                           |
                                                  +--------+----------+
                                                  | Primary DB        |
                                                  | (PostgreSQL +     |
                                                  |  PostGIS)         |
                                                  +-------------------+
                                                           ^
                                                           |
                                                  +--------+----------+
                                                  | Object Storage    |
                                                  | (AWS S3 / MinIO) |
                                                  +-------------------+

[ Background ML Training Pipeline ] --> [ Feature Store (Redis) ] --> [ Prediction Service ]
```

---

## Deliverable 2: Microservice Definitions

### 1. API Gateway
* **Purpose:** Single entry point, routing, security enforcement.
* **Responsibilities:** Request routing, rate limiting, JWT validation, SSL termination.
* **Inputs:** HTTP/WS requests from clients.
* **Outputs:** Routed requests to downstream services; 429/401/403 responses.
* **Dependencies:** Auth Service (for token verification), Service Registry.
* **Scaling Strategy:** Horizontal pod autoscaling (HPA) based on CPU/Network IO.
* **Failure Handling:** Circuit breakers on downstream services; returns cached fallbacks for station lists if Station Service is down.
* **Caching Strategy:** N/A (Delegates to downstream).
* **Rate Limiting:** Token bucket algorithm (e.g., 100 req/min for free users, 1000 for premium/fleet).

### 2. Auth Service
* **Purpose:** Identity management.
* **Responsibilities:** OTP generation/validation, Google/Apple OAuth, JWT issuance/refresh.
* **Inputs:** Phone number, OTP, OAuth tokens.
* **Outputs:** Access tokens, Refresh tokens.
* **Dependencies:** PostgreSQL, Redis (token blocklist), Twilio/Msg91 (SMS gateway).
* **Scaling Strategy:** HPA based on CPU.
* **Failure Handling:** If SMS gateway fails, fallback to secondary provider or queue retry.
* **Caching Strategy:** Cache active sessions in Redis.
* **Rate Limiting:** Strict limit on OTP generation (1 per minute per number) to prevent SMS bombing.

### 3. Station Service
* **Purpose:** Manages fuel station master data.
* **Responsibilities:** CRUD for stations, geospatial search (Nearest N within radius).
* **Inputs:** Lat/Lon, radius, filters (brand, fuel type).
* **Outputs:** List of station objects (ID, name, location, nozzle count).
* **Dependencies:** PostgreSQL (PostGIS).
* **Scaling Strategy:** Read-replicas for geospatial queries. HPA.
* **Failure Handling:** Return stale data from Redis if DB is unreachable.
* **Caching Strategy:** Aggressive Redis caching of station details by Station ID and spatial grid cells. TTL: 24 hours.
* **Rate Limiting:** Standard API limits.

### 4. Telemetry Ingestion Service
* **Purpose:** Receive high-volume GPS pings from mobile clients.
* **Responsibilities:** Validation, authentication, publishing to Kafka. *Does not* do heavy processing.
* **Inputs:** `{"user_hash": "x", "timestamp": "t", "lat": "y", "lon": "z", "speed": "s", "accuracy": "a"}`
* **Outputs:** Kafka messages to `gps.raw.pings` topic.
* **Dependencies:** Kafka.
* **Scaling Strategy:** Extremely aggressive HPA. Must handle >100k concurrent connections.
* **Failure Handling:** Local disk buffering (Kafka producer) if broker is down.
* **Caching Strategy:** None.
* **Rate Limiting:** Per-device rate limit (e.g., max 1 ping per 2 seconds) to reject malfunctioning clients.

### 5. Geofence Processor
* **Purpose:** Determine if a GPS ping is inside a station's geofence.
* **Responsibilities:** Consume Kafka pings, calculate distance to nearest stations using spatial indexing, emit entry/exit events.
* **Inputs:** Kafka `gps.raw.pings`.
* **Outputs:** Kafka `geofence.events` (ENTER, EXIT, DWELL).
* **Dependencies:** Redis (for fast station coordinate lookups), Kafka.
* **Scaling Strategy:** Partition Kafka topic by `user_hash` to maintain state per user on a single consumer instance. Scale by adding consumer groups/partitions.
* **Failure Handling:** Exactly-once processing semantics in Kafka.
* **Caching Strategy:** Station geofences (polygons/circles) cached in local memory (Guava/Caffeine) per pod, refreshed every 5 mins.
* **Rate Limiting:** N/A (Internal).

### 6. Visit Aggregator Service
* **Purpose:** Calculate the actual dwell time (Queue + Refuel) for a visit.
* **Responsibilities:** Listen to `geofence.events`. Track state (Approaching -> In Queue -> At Nozzle -> Departed). Write final visit record to DB.
* **Inputs:** Kafka `geofence.events`.
* **Outputs:** SQL INSERT to TimescaleDB (visit fact table), Kafka `visit.completed` event.
* **Dependencies:** TimescaleDB, Kafka.
* **Scaling Strategy:** Partition by `user_hash`.
* **Failure Handling:** If pod crashes, state is lost, but next geofence entry creates a new visit (acceptable edge case for V1).
* **Caching Strategy:** In-memory state for active visits.
* **Rate Limiting:** N/A.

### 7. Prediction Service
* **Purpose:** The brain. Calculates Total Trip Time (TTT).
* **Responsibilities:** Fetch driving time, fetch historical/live queue time, calculate refuel time, combine.
* **Inputs:** User Lat/Lon, Target Station IDs.
* **Outputs:** Array of `{"station_id", "drive_time", "queue_time", "refuel_time", "total_time", "confidence"}`.
* **Dependencies:** Location Service (Drive time), Redis (Live queue state), ML Feature Store.
* **Scaling Strategy:** HPA. This is CPU-intensive.
* **Failure Handling:** If ML model fails, fallback to pure heuristic model (Historical average + Live count).
* **Caching Strategy:** Predictions cached in Redis with a TTL of 60-90 seconds.
* **Rate Limiting:** N/A.

### 8. Location Service
* **Purpose:** Abstract third-party routing APIs and optimize costs.
* **Responsibilities:** Take origin/destination, return ETA. Utilize spatial grid caching to prevent duplicate API calls.
* **Inputs:** Origin Lat/Lon, Destination Lat/Lon.
* **Outputs:** Driving time in seconds.
* **Dependencies:** Google Maps API / Mappls API, Redis.
* **Scaling Strategy:** HPA.
* **Failure Handling:** Fallback to Haversine distance / assumed average city speed (e.g., 25 km/h) if external API fails entirely.
* **Caching Strategy:** **Crucial.** Spatial grid caching. Divide map into 500m x 500m grids. Cache route times between grids. TTL: 5-10 mins.
* **Rate Limiting:** Internal rate limiting to strictly stay under Google Maps quotas.

### 9. Real-time Push Service (WebSockets)
* **Purpose:** Push live queue updates to users looking at the map.
* **Responsibilities:** Manage WS connections, subscribe to Redis Pub/Sub channels (per city/station), broadcast updates.
* **Inputs:** Redis Pub/Sub messages from Prediction Service.
* **Outputs:** WS frames to connected clients.
* **Dependencies:** Redis Pub/Sub.
* **Scaling Strategy:** Sticky sessions at load balancer level, or use a shared Redis backbone to broadcast to all WS pods.
* **Failure Handling:** Client auto-reconnect with exponential backoff. State resync on reconnect.
* **Caching Strategy:** N/A.
* **Rate Limiting:** Max 1 update push per second per client.

---

## Deliverable 3: Technology Stack

| Layer | Technology | Justification |
| :--- | :--- | :--- |
| **Mobile Client** | Native Kotlin (Android) & Swift (iOS) | PRD mandates strict battery optimization and low-latency geofencing. Cross-platform frameworks (Flutter/React Native) have historically inferior background location handling and OS-level geofencing reliability compared to native APIs. |
| **Backend Primary** | Golang (Go) | Ideal for the Telemetry and Geofence services. Unmatched ability to handle tens of thousands of concurrent I/O bound connections (GPS streams) with low memory footprint and fast CPU compute. |
| **Backend ML/Heavy** | Python (FastAPI) | Used strictly for the Prediction Service and offline training pipelines. Unmatched ML ecosystem (Scikit-learn, XGBoost, Pandas). |
| **Primary DB** | PostgreSQL + PostGIS | ACID compliance for user/station data. PostGIS is the industry standard for geospatial queries (e.g., `ST_DWithin` for nearby stations). |
| **Time-Series DB** | TimescaleDB | Extension of Postgres. Optimized for high-volume `INSERTs` of GPS pings and visit timestamps. Automatic partitioning by time. |
| **Analytics DB** | ClickHouse | Columnar OLAP database. Perfect for running complex aggregations on billions of historical visits for Fleet Dashboards and internal analytics without impacting primary transactional DB. |
| **Caching** | Redis Cluster | Sub-millisecond latency for caching predictions, spatial routing grids, and managing live geofence states. Pub/Sub for WebSockets. |
| **Message Queue** | Apache Kafka | GPS data is an append-only, high-volume log. Kafka provides durable, exactly-once ingestion, replayability for ML retraining, and decoupling of ingestion from processing. |
| **Maps & Routing** | Google Maps SDK (Client), Distance Matrix API (Server) | Best routing data in India. Distance Matrix API allows batch lookup. *Trade-off: High cost, mitigated by aggressive spatial caching in Location Service.* |
| **Authentication** | Firebase Auth (for OAuth/OTP wrappers) + Custom JWT | Firebase handles the telecom OTP delivery complexity and Google/Apple sign-in natively. We issue our own JWTs for internal microservice auth to avoid vendor lock-in on the backend. |
| **Notifications** | Firebase Cloud Messaging (FCM) & Apple Push Notification Service (APNS) | Industry standard, reliable, free. |
| **Containerization** | Docker | Standardized environments across dev/staging/prod. |
| **Orchestration** | Kubernetes (EKS/GKE) | Auto-scaling, self-healing, service discovery, secret management. Required for a system with varying load profiles (peak commute hours). |
| **Infrastructure as Code** | Terraform | Immutable infrastructure, version-controlled cloud provisioning (AWS/GCP). |
| **CI/CD** | GitHub Actions + ArgoCD | GitOps workflow. GitHub builds Docker images, ArgoCD syncs them to Kubernetes. |
| **Observability** | OpenTelemetry + Prometheus + Grafana + Datadog (or Loki) | OpenTelemetry standardizes traces/metrics/logs. Prometheus for metrics, Grafana for dashboards, Datadog/Loki for log aggregation. |
| **ML Training** | MLflow + SageMaker / Vertex AI | Managed infrastructure for training queue prediction models, tracking experiments, and deploying models to endpoints. |

---

## Deliverable 4: Database Architecture

### 4.1 PostgreSQL (PostGIS) - Master Data
* **`users`**: `id (PK)`, `phone`, `name`, `vehicle_type`, `tank_capacity`, `created_at`.
* **`stations`**: `id (PK)`, `location (GEOMETRY(Point, 4326))`, `brand`, `operator`, `num_nozzles`, `operating_hours`, `fuel_types (ARRAY)`.
* **`fleet_accounts`**: `id (PK)`, `company_name`, `max_vehicles`, `subscription_status`.
* **`fleet_drivers`**: `id (PK)`, `fleet_account_id (FK)`, `user_id (FK)`, `driver_id_external`.
* **Indexes**: GIST index on `stations.location` (crucial for `ST_DWithin` radius queries). B-Tree on `users.phone`.

### 4.2 TimescaleDB - Time-Series & Visits
* **`gps_pings` (Hypertable)**: `time TIMESTAMPTZ (Partition Key)`, `user_hash`, `lat`, `lon`, `speed`, `accuracy`.
* **`visits` (Hypertable)**: `visit_id`, `station_id`, `user_hash`, `enter_time`, `nozzle_time` (nullable), `exit_time`, `total_dwell_secs`, `predicted_queue_secs`, `prediction_error_secs`.
* **Partitioning**: Automatically partitioned by time (e.g., 1 chunk per week).
* **Indexes**: B-Tree on (`station_id`, `enter_time`).

### 4.3 ClickHouse - Analytics
* **`visits_analytics`**: `station_id`, `city`, `date`, `hour`, `avg_dwell`, `p50_dwell`, `p90_dwell`, `total_visits`.
* **`fleet_daily_stats`**: `fleet_id`, `date`, `total_downtime_mins`, `total_drivers_active`.

### 4.4 Data Lifecycle & Archiving
* **Hot (0-30 days)**: GPS pings live in TimescaleDB.
* **Warm (30-180 days)**: GPS pings moved to S3 as Parquet files via TimescaleDB compression/pivot. Visits remain in TimescaleDB.
* **Cold (180+ days)**: Raw GPS pings dropped. Aggregated visit summaries moved to ClickHouse.
* **Backup Strategy**: Continuous WAL (Write-Ahead Logging) shipping to S3 for Postgres/TimescaleDB. Daily snapshots. Point-in-time recovery (PITR) enabled.
* **Replication**: Synchronous replication for Postgres (zero data loss on master failover). Async replication for ClickHouse.
* **Expected Growth**: 1M DAU * 1 ping/5secs = ~17M pings/day (~200GB/month). Visits: ~2M/day (~10GB/month). Architecture is sized to handle 10x this easily via Kafka partitioning and TimescaleDB chunking.

---

## Deliverable 5: Complete Data Flow Scenarios

**Scenario 1: User opens app**
1. App -> API Gateway -> Auth Service (Validates JWT).
2. App -> API Gateway -> Station Service (`GET /stations/nearby?lat=x&lon=y&radius=5000`).
3. Station Service checks Redis Cache (Spatial Grid Key). *Cache MISS.*
4. Station Service queries PostGIS: `SELECT * FROM stations WHERE ST_DWithin(location, point, 5000)`.
5. Station Service returns 8 stations to App. Caches result in Redis (TTL 60s).

**Scenario 2: User views list (Prediction Trigger)**
1. App -> API Gateway -> Prediction Service (`GET /predict?origin=x,y&stations=[1,2,3...]`).
2. Prediction Service checks Redis for cached predictions. *Cache MISS.*
3. Prediction Service calls Location Service for Driving Times for all 8 stations.
4. Location Service checks Spatial Grid Cache. *Cache HIT for 5, MISS for 3.* Fetches 3 from Google API, caches them.
5. Prediction Service queries Redis for `live_queue_state:station_id` (returns current active device count).
6. Prediction Service queries TimescaleDB/Feature Store for historical baseline queue time for current hour/day.
7. Prediction Service computes TTT. Caches in Redis (TTL 60s). Returns to App.

**Scenario 3 & 4: GPS enters Geofence**
1. App detects OS-level geofence trigger OR periodic background ping falls within 500m radius.
2. App -> API Gateway -> Telemetry Service (`POST /telemetry`).
3. Telemetry Service publishes to Kafka `gps.raw.pings`.
4. Geofence Processor consumes ping. Calculates distance to nearest station.
5. Distance < 100m (Nozzle radius). Geofence Processor publishes to Kafka `geofence.events` (`{"event": "NOZZLE_ENTER", "user": "hash", "station": 123}`).

**Scenario 5 & 6: Visit Starts/Ends (State Machine)**
1. Visit Aggregator consumes `NOZZLE_ENTER`. Checks Redis state. If state was `APPROACHING`, updates state to `REFUELING`, records `nozzle_time`.
2. Later, Geofence Processor detects ping > 150m from station. Publishes `STATION_EXIT`.
3. Visit Aggregator consumes `STATION_EXIT`. Calculates `total_dwell = exit_time - enter_time`. Calculates `queue_time = nozzle_time - enter_time`.
4. Visit Aggregator writes final record to TimescaleDB `visits` table.
5. Visit Aggregator publishes to Kafka `visit.completed`.

**Scenario 7: Prediction Engine Updates (The Flywheel)**
1. Prediction Service (or a dedicated updater worker) consumes `visit.completed`.
2. Worker calculates `prediction_error = actual_queue - predicted_queue`.
3. Worker updates Redis `live_queue_state:station_id` (decrement active count).
4. Worker pushes data to an ML Feature Store to be used in next batch model retrain (nightly).

**Scenario 8: Notifications sent**
1. Admin triggers "Price Hike" flag via Admin Dashboard -> Station Service.
2. Station Service publishes to Kafka `station.events`.
3. Notification Service consumes event. Queries Postgres for users who favorited this station.
4. Notification Service formats payload, sends batch to FCM/APNS.

**Scenario 9: Analytics updated**
1. TimescaleDB `visits` table is set up with a Continuous Aggregate.
2. Every 5 minutes, TimescaleDB automatically materializes `visits_analytics_5m` (grouping by station, hour).
3. Fleet Dashboard queries ClickHouse (synced from TimescaleDB) to show fleet managers updated downtime metrics.

---

## Deliverable 6: Geofencing Architecture

To solve the battery-drain constraint, we use a **Hybrid Client-Server Geofencing Model**.

* **Station Radii:**
    * **Outer Radius (500m):** Triggers app wake-up and increased GPS sampling.
    * **Queue Radius (100m):** Infers user is in line.
    * **Nozzle Radius (15-20m):** Infers fueling has started.
    * **Exit Radius (150m):** Confirms departure.
* **Entry/Exit Detection:**
    * *Client Side:* Uses native OS geofencing (Android `GeofencingClient`, iOS `CLRegion`) for the 500m Outer Radius to wake the app from a killed state.
    * *Server Side:* Once awake, app sends high-frequency pings (1 per 2-3 sec). Server calculates exact Haversine distance to nozzle to trigger precise `NOZZLE_ENTER` and `STATION_EXIT` events. OS geofencing is too inaccurate at 15m.
* **GPS Sampling Strategy:**
    * *Default (App Closed):* OS deferred polling (saves extreme battery, accuracy ~100m).
    * *Navigating:* 1 ping per 5 seconds.
    * *Inside 500m:* 1 ping per 2 seconds (High accuracy requested).
* **Battery Optimization:** The app requests `ACCESS_FINE_LOCATION` only when the user explicitly navigates, and drops to `ACCESS_COARSE_LOCATION` when idle.
* **False Detection Prevention:** Server-side logic requires *consecutive* pings (e.g., 3 out of 4) inside the nozzle radius to trigger `NOZZLE_ENTER`. Prevents a driver passing by the front of the station on a public road from being logged as a visit.
* **Spoof Detection:** Server-side velocity checks. If `distance_between_pings / time_delta > 300 km/h`, the ping is dropped and the user_hash is flagged for audit.
* **Cold Start:** If a station has no defined precise polygons, the system falls back to a simple circular radius based on the station's lat/lon.
* **Permission Handling:** If user revokes background location, app relies *only* on OS foreground geofencing during active navigation.
* **Offline Behavior:** App buffers pings in local SQLite database. When connectivity restores, it batches uploads the pings to the Telemetry Service (with original timestamps, not current time).

---

## Deliverable 7: Prediction Engine Design

The prediction engine uses a **Hybrid Heuristic-Machine Learning Pipeline**.

**Inputs:**
1. **H (Historical Baseline):** Median queue time for this station, this hour, this day-of-week, over the last 4 weeks.
2. **L (Live Signal):** Number of currently active user devices inside the station's geofence (`live_queue_state` from Redis).
3. **C (Capacity):** Station's number of nozzles.
4. **V (Vehicle Type):** User's declared vehicle type (determines Refuel Time: Auto=3min, Sedan=5min, SUV=7min).
5. **E (External Factors):** Boolean flags for Price Hike Day, Holiday, Extreme Weather.

**Calculation Logic (V1 Hybrid Approach):**
* **Refuel Time ($RT$):** Static lookup based on Vehicle Type + historical station pump pressure (if available). $RT = f(VehicleType)$.
* **Queue Time ($QT$):**
    * If $L == 0$ (No live data): $QT = H$ (Fallback to heuristic).
    * If $L > 0$:
        * Calculate current inferred throughput: $T = L / \text{Average Dwell Time of active users (so far)}$.
        * If $L > C \times 2$ (Station is overwhelmed): $QT = H \times \text{Surge Multiplier}$.
        * Else: $QT = (L / C) \times \text{Avg Service Rate}$.
* **Total Trip Time ($TTT$):** $TTT = \text{Driving Time} + \max(0, QT) + RT$.
* **Confidence Score:** 
    * High (0.9): Live data ($L > 3$) + High historical volume.
    * Medium (0.6): Live data ($L \le 3$) or Moderate historical volume.
    * Low (0.3): No live data + Low historical volume (Cold Start).

**Future ML Transition (V2+):**
An XGBoost model will replace the heuristic $QT$ calculation. Features fed to the model: $H, L, C, E$, plus traffic speed on adjacent roads, and time-since-last-price-change. The model predicts $QT$ directly. The heuristic remains the hardcoded fallback if the ML endpoint fails.

---

## Deliverable 8: Real-time System Design

* **Why Kafka?** GPS telemetry is a firehose. We cannot write synchronous DB writes for every ping. Kafka absorbs burst traffic (e.g., when 50,000 drivers suddenly start navigating home at 6 PM) and allows downstream services (Geofence, Aggregator) to consume at their own pace without dropping data.
* **Why Redis Pub/Sub?** Kafka is too heavy for pushing live updates to 10,000 concurrently open WebSocket connections. Prediction Service calculates a new queue time for Station X -> Publishes to Redis Channel `station_updates:city_id`. WebSocket gateway pods subscribe to this channel and instantly push to connected clients viewing that city.
* **Scaling WebSockets:** Use a dedicated WS Gateway (e.g., Centrifugo or custom Go server). Load balancer must use IP hash (sticky sessions) or the gateway must use a Redis backbone to share connection state so a broadcast reaches all pods.
* **Failure Recovery:** If a WS connection drops, the mobile client automatically reconnects. Upon reconnection, it sends its last received `prediction_timestamp`. The server sends any missed updates that occurred in the interim.

---

## Deliverable 9: Security Architecture

* **Authentication:** Firebase Auth handles initial login. We mint a custom JWT containing `user_id` and `roles`. All internal microservice-to-service calls use mTLS (mutual TLS) via Kubernetes service mesh (e.g., Istio).
* **Encryption:** TLS 1.3 in transit. AES-256 encryption at rest for PostgreSQL and S3 buckets.
* **RBAC:** JWT claims map to roles (`USER`, `FLEET_MANAGER`, `ADMIN`). API Gateway enforces route access based on these claims.
* **Secrets Management:** HashiCorp Vault. K8s pods mount secrets as environment variables via Vault Agent sidecar. No secrets in code or standard K8s secrets.
* **API Security:** Rate limiting at API Gateway. Correlation IDs injected in headers for tracing.
* **GPS Spoof Protection:** 
    * *Client:* Detect mock locations (Android `isMockProvider` API) and reject pings.
    * *Server:* Physics-based anomaly detection. Calculate acceleration vectors. If $a > 20 m/s^2$ or speed $> 50 m/s$ (180 km/h) in a city, flag and drop.
    * *Replay Protection:* Telemetry pings must include a monotonically increasing nonce/timestamp. Server rejects out-of-order pings.
* **Data Anonymization (DPDP Act Compliance):** PII (phone, name) is stored in Postgres. The `user_hash` (SHA-256 of user ID + salt) is the *only* identifier used in Kafka, TimescaleDB (GPS/Visits), and Redis. If the Postgres DB is breached, the location data cannot be mapped back to a person without the salt.
* **Injection/XSS/CSRF:** Parameterized queries (via ORM) prevent SQLi. React automatically escapes XSS. CSRF irrelevant as we are a stateless JWT API, not cookie-based session auth.
* **Audit Logs:** All writes to `stations`, `users`, and `fleet_accounts` tables are captured via Postgres logical replication to an immutable `audit_log` table (or Kafka topic) recording who changed what and when.

---

## Deliverable 10: Scalability Strategy

* **10 Users:** Single node K8s cluster. All services run on 1 pod. Postgres master + replica on same DB instance. Cost: ~$100/mo.
* **100 Users:** Same as above. No bottlenecks.
* **10,000 Users (City Launch):** 
    * *Bottleneck:* PostGIS geospatial queries under load.
    * *Strategy:* Add read-replicas for Station Service. Introduce Redis caching. Provision small Kafka cluster (3 brokers).
* **100,000 Users (Multiple Cities):**
    * *Bottleneck:* Telemetry ingestion I/O. Location Service Google Maps API quotas/costs.
    * *Strategy:* Scale Telemetry and Geofence Go pods to 10+ instances. Implement aggressive spatial grid caching in Location Service to drop Google API calls by 80%.
* **1 Million Users (National Scale):**
    * *Bottleneck:* Kafka partition limits, TimescaleDB write IOPS, WebSocket connection memory.
    * *Strategy:* Partition Kafka `gps.raw.pings` by `city_id` (50 partitions). Scale TimescaleDB by adding more CPU/RAM and ensuring disks are high-IOPS NVMe. Shard WebSocket gateways by city.
* **10 Million Users (Future EV + Multi-fuel):**
    * *Bottleneck:* Database horizontal scaling limits. Analytics query times.
    * *Strategy:* Migrate from monolithic Postgres to Citus (distributed Postgres) for station/user data. TimescaleDB handles time-series natively. ClickHouse cluster scales horizontally for analytics. Introduce edge computing (e.g., AWS CloudFront Functions) to cache static station data at CDN edges.

---

## Deliverable 11: Cost Optimization Strategies

* **Google Maps API Cost (Highest Risk):** A naive implementation costs $10,000+/month. *Optimization:* Spatial Grid Caching. Divide the map into 500m squares. If User A asks for route from Square 1 to Station X, cache the result. If User B in Square 1 asks 10 seconds later, serve from Redis. This reduces API calls by ~90%.
* **Database Cost:** TimescaleDB compression reduces storage footprint by ~90-95% for old GPS data. Moving cold data to S3 Parquet is 1/5th the cost of database storage.
* **Compute Cost:** Use Kubernetes Cluster Autoscaler and Karpenter to spin down nodes during off-peak hours (e.g., 1 AM - 5 AM).
* **Storage Cost:** Lifecycle policies on S3 buckets to automatically move Parquet files from Standard to Glacier after 6 months.
* **Notification Cost:** Batch FCM payloads. Instead of 1 API call per user, send 1 multicast message to 1000 users.
* **AI/ML Cost:** Do not run real-time inference on GPUs. Queue prediction using XGBoost is highly optimized for CPU. Use serverless inference (AWS Lambda) for batch scoring, scaling to zero when not training.

---

## Deliverable 12: Observability

* **Logging:** Structured JSON logs (Golang `zap`, Python `structlog`). Shipped via Fluentbit to Datadog/Loki.
* **Metrics:** Prometheus scrapes K8s pods. Key metrics:
    * *App:* `telemetry_pings_ingested_per_sec`, `predictions_cache_hit_ratio`, `websocket_active_connections`.
    * *Business:* `prediction_mae (Mean Absolute Error)`, `geofence_false_positive_rate`, `active_cities`.
* **Tracing:** OpenTelemetry SDKs. Trace a request from API Gateway -> Station Service -> Location Service -> Prediction Service to find exactly where latency spikes occur.
* **Alerts:**
    * P1 (Page On-Call): Prediction Service latency > 2s. Kafka consumer lag > 10k messages.
    * P2 (Slack): Google Maps API quota hits 80%.
* **Dashboards:** Grafana dashboards for infra. Metabase/Superset embedded in Admin/Fleet dashboards for business metrics.
* **Crash Monitoring:** Sentry for Mobile (iOS/Android) and Backend services.
* **Prediction Accuracy Monitoring:** Automated nightly job calculating MAE (Mean Absolute Error) between `predicted_queue_secs` and `actual_queue_time` in the `visits` table. If MAE increases week-over-week, alert the Data Science team (indicates data drift).

---

## Deliverable 13: Disaster Recovery

* **Multi-Region Deployment:** V1 is Single Region (e.g., Mumbai `ap-south-1`) to reduce costs and complexity. 
* **Database Backup:** Postgres: Continuous WAL archiving to S3 (cross-AZ). TimescaleDB: Native backup to S3.
* **RPO (Recovery Point Objective):** < 5 minutes. Achieved via synchronous replication within the primary region.
* **RTO (Recovery Time Objective):** < 15 minutes. K8s automatically reschedules failed pods. If the entire AZ goes down, EBS volumes are replicated cross-AZ; K8s recovers in a different AZ automatically.
* **Downtime Strategy:** If the Prediction Service dies, the API Gateway routes to a "Degraded Mode" fallback service that returns purely distance-based results with a "Live predictions temporarily unavailable" banner, rather than returning 500 errors.
* **Rollback Strategy:** ArgoCD tracks Git commits. If a bad deployment occurs, reverting the Git commit triggers an automatic rollback to the previous Docker image.

---

## Deliverable 14: Future Architecture Evolution

* **Version 1 (Current):** CNG focused. Heuristic + Light ML. Crowd-sourced GPS only.
* **Version 2 (Year 2 - EV Integration):** 
    * *New Component:* **OCPP Gateway**. Integrates directly with EV charger hardware to pull real-time charger status (occupied, charging speed, faults). Eliminates the need for geofence-guessing for EVs.
    * *New Component:* **Pricing Service**. EV charging prices are dynamic (time-of-use). Needs a separate pricing calculation module.
* **Version 3 (Year 3 - Enterprise & Fleet AI):**
    * *New Component:* **Route Optimization Engine**. Moves from "point A to Station" to "Multi-stop delivery route incorporating fuel stops".
    * *Data Warehouse:* Snowflake integration for enterprise customers to query their own isolated fleet data securely.
* **Version 5 (Year 5 - IoT, Camera, OBD):**
    * *New Ingestion Path:* **IoT Hub (MQTT)**. Instead of just smartphones, ingest data from Vehicle OBD-II ports (exact fuel level, tank pressure) and Station IP Cameras (computer vision queue counting).
    * *Architecture Change:* Shift from pure batch ML training to Streaming ML (e.g., Apache Flink) to react to camera-based queue counts in real-time.

---

## Deliverable 15: Folder Structure

```text
fueliq-monorepo/
├── .github/
│   └── workflows/
│       ├── backend-ci.yml
│       ├── frontend-ci.yml
│       └── infra-deploy.yml
├── infrastructure/
│   ├── terraform/
│   │   ├── modules/
│   │   │   ├── eks/
│   │   │   ├── rds/
│   │   │   ├── kafka/
│   │   │   └── redis/
│   │   ├── dev/
│   │   ├── staging/
│   │   └── prod/
│   ├── kubernetes/
│   │   ├── base/
│   │   └── overlays/
│   └── docker/
│       ├── Dockerfile.go
│       ├── Dockerfile.python
│       └── Dockerfile.react
├── backend/
│   ├── go-services/
│   │   ├── cmd/                    # Entry points
│   │   ├── internal/
│   │   │   ├── auth/
│   │   │   ├── station/
│   │   │   ├── telemetry/
│   │   │   ├── geofence/
│   │   │   ├── location/
│   │   │   └── prediction/
│   │   ├── pkg/                    # Shared Go libraries (Kafka clients, DB utils)
│   │   └── go.mod
│   ├── python-services/
│   │   ├── prediction_ml/
│   │   │   ├── train/              # Offline training scripts
│   │   │   ├── serve/              # FastAPI inference server
│   │   │   └── requirements.txt
│   │   └── analytics_worker/
│   └── db/
│       ├── migrations/             # Postgres schema migrations (golang-migrate)
│       └── seeds/
├── mobile/
│   ├── android/                    # Native Kotlin app
│   │   ├── app/
│   │   ├── data/
│   │   ├── domain/
│   │   └── presentation/
│   └── ios/                        # Native Swift app
│       ├── FuelIQ/
│       ├── Models/
│       ├── Views/
│       └── ViewModels/
├── web/
│   ├── fleet-dashboard/            # React (Fleet Managers)
│   │   ├── src/
│   │   ├── public/
│   │   └── package.json
│   └── admin-dashboard/            # React (Internal Ops)
│       ├── src/
│       ├── public/
│       └── package.json
├── shared/
│   └── api-contracts/              # OpenAPI / Proto definitions
│       ├── station.proto
│       └── telemetry.proto
└── docs/
    ├── architecture/
    ├── runbooks/                   # Incident response playbooks
    └── prd/
```