# PHASE 3 — DATABASE DESIGN & API SPECIFICATION

**Document Type:** Database & API Contract Specification
**Author:** Staff Backend Engineer
**Status:** Implementation-Ready

---

## Deliverable 1 — Complete ER Diagram

```text
[ USERS ] 1---* [ VEHICLES ]
    |
    | 1
    |
    * (M:N via favorites)
    |
[ STATIONS ] *---1 [ STATION_OPERATORS ]
    |
    | 1
    |
    * (1:M)
    |
[ VISITS ] (TimescaleDB Hypertable)
    |
    | 1
    |
    * (1:M)
    |
[ FEEDBACK ]

[ USERS ] 1---* [ DEVICE_SESSIONS ]
[ USERS ] 1---* [ NOTIFICATION_LOGS ]

[ FLEET_ACCOUNTS ] 1---* [ FLEET_DRIVERS ] *---1 [ USERS ]
[ FLEET_ACCOUNTS ] 1---* [ FLEET_VEHICLES ]

[ ROLES ] *---* [ PERMISSIONS ] (Via ROLE_PERMISSIONS)
[ USERS ] *---1 [ ROLES ]

[ API_KEYS ] *---1 [ FLEET_ACCOUNTS ] OR [ USERS ]

[ AUDIT_LOGS ] (Standalone - Immutable)
[ FEATURE_FLAGS ] (Standalone)
```

### Relationship Breakdown
* **One-to-Many:** User -> Vehicles, User -> Device Sessions, Operator -> Stations, Station -> Visits, Visit -> Feedback, Fleet -> Fleet Drivers, Fleet -> Fleet Vehicles.
* **Many-to-Many:** Users <-> Stations (via `user_favorites`), Roles <-> Permissions (via `role_permissions`).
* **One-to-One:** Fleet Driver -> User (A user can only be a driver for one fleet in V1).

---

## Deliverable 2 — Database Tables

### 1. `users`
* **Purpose:** Core identity. PII is isolated here; downstream services use `user_hash`.
* **Columns:**
  * `id` (UUID, PK, Default: `gen_random_uuid()`)
  * `phone` (VARCHAR(15), Unique, Not Null) - E.164 format.
  * `full_name` (VARCHAR(100))
  * `email` (VARCHAR(255), Unique)
  * `role_id` (UUID, FK -> roles.id, Not Null)
  * `is_phone_verified` (BOOLEAN, Default: false)
  * `created_at` (TIMESTAMPTZ, Default: `now()`)
  * `updated_at` (TIMESTAMPTZ, Default: `now()`)
* **Constraints:** Check constraint on phone regex `^\+[1-9]\d{1,14}$`.

### 2. `vehicles`
* **Purpose:** Determines refueling time calculation parameters.
* **Columns:**
  * `id` (UUID, PK)
  * `user_id` (UUID, FK -> users.id, Not Null)
  * `fuel_type` (ENUM: `CNG`, `PETROL`, `DIESEL`, `EV`, `HYDROGEN`)
  * `vehicle_class` (ENUM: `AUTO_RICKSHAW`, `HATCHBACK`, `SEDAN`, `SUV`, `COMMERCIAL`)
  * `tank_capacity_liters` (DECIMAL(5,2)) - Null for EV.
  * `battery_capacity_kwh` (DECIMAL(5,2)) - Null for ICE/CNG.
  * `is_primary` (BOOLEAN, Default: false)
* **Constraints:** Check `tank_capacity_liters > 0` if not null.

### 3. `station_operators`
* **Purpose:** Master list of brands (e.g., Adani TotalGas, IOCL).
* **Columns:**
  * `id` (UUID, PK)
  * `name` (VARCHAR(100), Not Null)
  * `country_code` (VARCHAR(3), Default: 'IND')

### 4. `stations`
* **Purpose:** Geospatial master data for fueling infrastructure.
* **Columns:**
  * `id` (UUID, PK)
  * `operator_id` (UUID, FK -> station_operators.id)
  * `name` (VARCHAR(255), Not Null)
  * `location` (GEOMETRY(Point, 4326), Not Null) - PostGIS.
  * `geofence_polygon` (GEOMETRY(Polygon, 4326)) - Precise boundaries.
  * `num_nozzles` (INTEGER, Not Null) - Drives capacity calculation.
  * `fuel_types_available` (VARCHAR[]), e.g., `{'CNG', 'PETROL'}`.
  * `operating_hours` (JSONB) - `{"mon": "06:00-23:00", "tue": "..."}`
  * `is_active` (BOOLEAN, Default: true)
* **Indexes:** GiST on `location` and `geofence_polygon`.

### 5. `visits` (Conceptual - Mapped to TimescaleDB)
* **Purpose:** The source of truth for prediction training data.
* **Columns:**
  * `id` (BIGINT, PK, Auto-increment)
  * `station_id` (UUID, FK -> stations.id, Not Null)
  * `user_hash` (VARCHAR(64), Not Null) - SHA-256 of user.id. No PII.
  * `vehicle_class` (VARCHAR(50))
  * `entered_at` (TIMESTAMPTZ, Not Null)
  * `nozzle_reached_at` (TIMESTAMPTZ)
  * `exited_at` (TIMESTAMPTZ)
  * `predicted_queue_secs` (INTEGER)
  * `actual_queue_secs` (INTEGER) - Generated: `nozzle_reached_at - entered_at`
  * `actual_refuel_secs` (INTEGER) - Generated: `exited_at - nozzle_reached_at`
  * `prediction_error_secs` (INTEGER) - Generated: `actual_queue_secs - predicted_queue_secs`
* **Partitioning:** TimescaleDB hypertable partitioned by `entered_at` (e.g., weekly).

### 6. `user_favorites`
* **Purpose:** Quick access for users.
* **Columns:**
  * `user_id` (UUID, FK -> users.id)
  * `station_id` (UUID, FK -> stations.id)
* **Keys:** Composite Primary Key (`user_id`, `station_id`).

### 7. `fleet_accounts`
* **Purpose:** B2B tenant isolation.
* **Columns:**
  * `id` (UUID, PK)
  * `company_name` (VARCHAR(255), Not Null)
  * `subscription_tier` (ENUM: `FREE`, `PRO`, `ENTERPRISE`)
  * `max_vehicles` (INTEGER)

### 8. `fleet_drivers`
* **Purpose:** Links users to fleets.
* **Columns:**
  * `id` (UUID, PK)
  * `fleet_id` (UUID, FK -> fleet_accounts.id)
  * `user_id` (UUID, FK -> users.id, Unique)
  * `employee_id` (VARCHAR(50))

### 9. `roles` & `permissions` & `role_permissions`
* **Purpose:** Granular RBAC.
* **Roles:** `SUPER_ADMIN`, `FLEET_MANAGER`, `DRIVER`, `FREE_USER`, `PREMIUM_USER`.
* **Permissions:** `stations.read`, `predictions.read`, `fleet.analytics`, `admin.stations.write`.
* **role_permissions:** Mapping table (role_id, permission_id).

### 10. `api_keys`
* **Purpose:** B2B API access.
* **Columns:**
  * `id` (UUID, PK)
  * `owner_id` (UUID) - Can be user or fleet.
  * `owner_type` (ENUM: `USER`, `FLEET`)
  * `key_hash` (VARCHAR(64), Not Null) - Never store plaintext.
  * `key_prefix` (VARCHAR(8), Not Null) - For identification (e.g., `fqi_live_...`).
  * `scopes` (VARCHAR[])
  * `expires_at` (TIMESTAMPTZ)

### 11. `audit_logs`
* **Purpose:** Immutable ledger for compliance.
* **Columns:**
  * `id` (BIGINT, PK)
  * `actor_id` (UUID)
  * `action` (VARCHAR(50), Not Null) - e.g., `STATION.UPDATE`
  * `resource_type` (VARCHAR(50))
  * `resource_id` (UUID)
  * `metadata` (JSONB)
  * `created_at` (TIMESTAMPTZ, Default: `now()`)

---

## Deliverable 3 — Index Strategy

| Index Type | Table.Column | Purpose | Optimizes Query |
| :--- | :--- | :--- | :--- |
| **GiST** | `stations.location` | Spatial indexing. | `SELECT * FROM stations WHERE ST_DWithin(location, point, 5000)` |
| **GiST** | `stations.geofence_polygon` | Polygon containment. | `SELECT * FROM stations WHERE ST_Contains(geofence_polygon, point)` |
| **B-Tree** | `users.phone` | Exact lookups, uniqueness. | `SELECT * FROM users WHERE phone = '+91...'` |
| **B-Tree** | `visits.station_id, visits.entered_at DESC` | Composite for time-series fetching. | `SELECT * FROM visits WHERE station_id = X ORDER BY entered_at DESC LIMIT 100` |
| **Hash** | `api_keys.key_hash` | O(1) lookup for authentication. | `SELECT * FROM api_keys WHERE key_hash = '...'` |
| **Partial** | `users (id) WHERE is_phone_verified = true` | Restricts index size to active users. | Auth flows filtering out unverified users. |
| **GIN** | `audit_logs.metadata` | Fast search inside JSONB. | `SELECT * FROM audit_logs WHERE metadata @> '{"status": "failed"}'` |

---

## Deliverable 4 — Prisma Schema

```prisma
generator client {
  provider = "prisma-client-js"
}

datasource db {
  provider = "postgresql"
  url      = env("DATABASE_URL")
}

enum FuelType {
  CNG
  PETROL
  DIESEL
  EV
  HYDROGEN
}

enum VehicleClass {
  AUTO_RICKSHAW
  HATCHBACK
  SEDAN
  SUV
  COMMERCIAL
}

enum RoleName {
  SUPER_ADMIN
  FLEET_MANAGER
  DRIVER
  FREE_USER
  PREMIUM_USER
}

model User {
  id              String    @id @default(uuid())
  phone           String    @unique
  fullName        String?   @map("full_name")
  email           String?   @unique
  roleId          String    @map("role_id")
  isPhoneVerified Boolean   @default(false) @map("is_phone_verified")
  createdAt       DateTime  @default(now()) @map("created_at")
  updatedAt       DateTime  @updatedAt @map("updated_at")

  role            Role      @relation(fields: [roleId], references: [id])
  vehicles        Vehicle[]
  favorites       UserFavorite[]
  fleetDriver     FleetDriver?

  @@map("users")
}

model Vehicle {
  id                 String       @id @default(uuid())
  userId             String       @map("user_id")
  fuelType           FuelType     @map("fuel_type")
  vehicleClass       VehicleClass @map("vehicle_class")
  tankCapacityLiters Decimal?     @map("tank_capacity_liters") @db.Decimal(5, 2)
  batteryCapacityKwh Decimal?     @map("battery_capacity_kwh") @db.Decimal(5, 2)
  isPrimary          Boolean      @default(false) @map("is_primary")

  user               User         @relation(fields: [userId], references: [id], onDelete: Cascade)

  @@map("vehicles")
}

model Station {
  id                 String       @id @default(uuid())
  operatorId         String?      @map("operator_id")
  name               String
  location           Unsupported("geometry(Point, 4326)")
  geofencePolygon    Unsupported("geometry(Polygon, 4326)?")
  numNozzles         Int          @map("num_nozzles")
  fuelTypesAvailable String[]     @map("fuel_types_available")
  operatingHours     Json         @map("operating_hours")
  isActive           Boolean      @default(true) @map("is_active")

  operator           StationOperator? @relation(fields: [operatorId], references: [id])
  favorites          UserFavorite[]
  
  @@index([location], map: "idx_station_location", type: GiST)
  @@map("stations")
}

model UserFavorite {
  userId    String  @map("user_id")
  stationId String  @map("station_id")

  user      User    @relation(fields: [userId], references: [id], onDelete: Cascade)
  station   Station @relation(fields: [stationId], references: [id], onDelete: Cascade)

  @@id([userId, stationId])
  @@map("user_favorites")
}

model FleetAccount {
  id               String  @id @default(uuid())
  companyName      String  @map("company_name")
  subscriptionTier String  @default("FREE") @map("subscription_tier")
  maxVehicles      Int     @default(5) @map("max_vehicles")

  drivers          FleetDriver[]
  apiKeys          ApiKey[] @relation("FleetApiKeys")

  @@map("fleet_accounts")
}

model FleetDriver {
  id         String  @id @default(uuid())
  fleetId    String  @map("fleet_id")
  userId     String  @unique @map("user_id")
  employeeId String? @map("employee_id")

  fleet      FleetAccount @relation(fields: [fleetId], references: [id], onDelete: Cascade)
  user       User         @relation(fields: [userId], references: [id], onDelete: Cascade)

  @@map("fleet_drivers")
}

model Role {
  id         String   @id @default(uuid())
  name       RoleName @unique
  permissions Permission[]

  @@map("roles")
}

model Permission {
  id         String @id @default(uuid())
  name       String @unique
  roles      Role[]

  @@map("permissions")
}

model ApiKey {
  id         String   @id @default(uuid())
  ownerId    String   @map("owner_id")
  ownerType  String   @map("owner_type") // USER or FLEET
  keyHash    String   @unique @map("key_hash")
  keyPrefix  String   @map("key_prefix")
  scopes     String[] 
  expiresAt  DateTime? @map("expires_at")

  fleet      FleetAccount? @relation("FleetApiKeys", fields: [ownerId], references: [id])

  @@map("api_keys")
}

// Note: 'visits' and 'audit_logs' are managed via raw SQL / TimescaleDB 
// and not mapped in Prisma to avoid schema generator conflicts with hypertables.
```

---

## Deliverable 5 — API Design

### Authentication
* **`POST /v1/auth/send-otp`**
  * **Body:** `{"phone": "+919876543210"}`
  * **Response 200:** `{"message": "OTP sent", "expiry_seconds": 300}`
* **`POST /v1/auth/verify-otp`**
  * **Body:** `{"phone": "+919876543210", "otp": "1234", "device_info": {"os": "ios", "model": "iPhone 14"}}`
  * **Response 200:** `{"access_token": "jwt...", "refresh_token": "jwt...", "user": {...}}`

### Stations
* **`GET /v1/stations/nearby`**
  * **Query:** `lat`, `lon`, `radius_meters` (max 10000), `fuel_type` (default CNG), `limit` (max 50), `offset`
  * **Auth:** Required
  * **Response 200:** `{"data": [{ "id": "uuid", "name": "...", "distance_meters": 1200, "location": {"lat": ..., "lon": ...} }], "meta": {"total": 12}}`

### Predictions (The Core)
* **`POST /v1/predictions/batch`**
  * **Auth:** Required
  * **Body:** `{"origin": {"lat": 28.4, "lon": 77.1}, "station_ids": ["uuid1", "uuid2", "uuid3"], "vehicle_id": "uuid"}`
  * **Response 200:** `{"predictions": [{ "station_id": "uuid1", "drive_time_secs": 600, "queue_time_secs": 1200, "refuel_time_secs": 300, "total_time_secs": 2100, "confidence": 0.85 }]}`

### Navigation & Telemetry
* **`POST /v1/telemetry`**
  * **Auth:** Required (JWT or API Key)
  * **Body:** `{"user_hash": "sha...", "timestamp": "2023-10-27T10:00:00Z", "lat": 28.4, "lon": 77.1, "speed_mps": 5.5, "accuracy_meters": 10, "batch_id": "uuid"}`
  * **Response 202:** `{"status": "accepted"}` (Fire and forget).

### Favorites
* **`POST /v1/stations/{station_id}/favorites`** -> 201 Created
* **`DELETE /v1/stations/{station_id}/favorites`** -> 204 No Content

### Fleet Analytics
* **`GET /v1/fleet/analytics/downtime`**
  * **Auth:** Fleet Manager Role
  * **Query:** `start_date`, `end_date`, `group_by` (station | driver)
  * **Response 200:** `{"data": [{"station_id": "uuid", "total_downtime_mins": 4500, "avg_queue_mins": 15}], "meta": {...}}`

### Admin
* **`PATCH /v1/admin/stations/{station_id}`**
  * **Auth:** Super Admin
  * **Body:** `{"num_nozzles": 6, "is_active": false}`

---

## Deliverable 6 — WebSocket APIs

**Connection:** `wss://api.fueliq.io/v1/ws?token=jwt...`

### Events Specification

#### `prediction.updated`
* **Producer:** Prediction Service
* **Consumer:** Mobile App (Map View)
* **Payload:** `{"station_id": "uuid", "total_time_secs": 1800, "confidence": 0.9, "reason": "live_dwell_update"}`
* **Ordering:** Per station channel.
* **Ack:** Client sends `{"ack": "event_id"}`.

#### `visit.ended`
* **Producer:** Visit Aggregator Service
* **Consumer:** Backend (ML Feature Store), Mobile App
* **Payload:** `{"user_hash": "sha...", "station_id": "uuid", "actual_queue_secs": 900, "prediction_error_secs": -120}`

#### `notification.push`
* **Producer:** Notification Service
* **Consumer:** Mobile App
* **Payload:** `{"id": "uuid", "title": "Price Hike Alert", "body": "CNG prices rising tomorrow. Station X has a 45 min queue."}`

**Reconnect Strategy:** Exponential backoff starting at 1s, max 30s. Client sends `last_received_event_id` on reconnect to prevent missed events.

---

## Deliverable 7 — Validation Rules

| Field | Rule | Regex / Logic | Error Code |
| :--- | :--- | :--- | :--- |
| **Phone** | E.164 format, India only | `^\+91[6-9]\d{9}$` | `INVALID_PHONE_FORMAT` |
| **OTP** | Exactly 4 digits, numeric | `^\d{4}$` | `INVALID_OTP` |
| **Lat/Lon** | Valid WGS84 bounds | Lat: `[-90, 90]`, Lon: `[-180, 180]` | `INVALID_COORDINATES` |
| **Radius** | Positive, capped | `> 0 AND <= 10000` | `INVALID_RADIUS` |
| **GPS Accuracy** | Reject highly inaccurate pings | `accuracy_meters <= 50` (Server drops >50m) | `GPS_LOW_ACCURACY` (Silent drop) |
| **Speed** | Physics check | `speed_mps >= 0 AND speed_mps <= 100` (360 km/h) | `SPOOF_DETECTED` (Silent drop) |
| **Tank Capacity** | Vehicle constraints | `tank_capacity_liters >= 5 AND <= 100` | `INVALID_TANK_SIZE` |
| **Station ID** | Valid UUID v4 | Regex UUID | `INVALID_UUID` |

---

## Deliverable 8 — Error Handling

Standard error envelope following **RFC 7807 (Problem Details for HTTP APIs)**.

```json
{
  "type": "https://api.fueliq.io/errors/prediction-unavailable",
  "title": "Prediction Unavailable",
  "status": 503,
  "detail": "Station does not have enough data to generate a reliable prediction.",
  "instance": "/v1/predictions/batch",
  "trace_id": "abc-123-def-456"
}
```

**Error Catalog:**
* `400 BAD_REQUEST`: `VALIDATION_ERROR` (Include `errors` array detailing fields).
* `401 UNAUTHORIZED`: `INVALID_TOKEN`, `TOKEN_EXPIRED`.
* `403 FORBIDDEN`: `INSUFFICIENT_SCOPES`, `FLEET_LIMIT_EXCEEDED`.
* `404 NOT_FOUND`: `STATION_NOT_FOUND`, `USER_NOT_FOUND`.
* `429 TOO_MANY_REQUESTS`: `RATE_LIMIT_EXCEEDED` (Include `retry_after` header in seconds).
* `502 BAD_GATEWAY`: `GOOGLE_MAPS_API_FAILURE`.
* `503 SERVICE_UNAVAILABLE`: `PREDICTION_ENGINE_OVERLOADED`.

---

## Deliverable 9 — Versioning

* **Strategy:** URL Path Versioning (`/v1/`, `/v2/`).
* **Headers:** `API-Version: 2023-10-27` allowed for minor tweaks without path change.
* **Deprecation:** When V2 launches, V1 responses include header `Deprecation: true` and `Sunset: Sat, 01 Jan 2025 00:00:00 GMT`.
* **Backward Compatibility:** V2 must not break existing V1 contracts. Additive changes only (new optional fields). Removals require a major version bump.

---

## Deliverable 10 — Rate Limits

| Tier | Limits (Per Minute) | Algorithm |
| :--- | :--- | :--- |
| **Anonymous** | 5 auth requests | Token Bucket (IP based) |
| **Free User** | 60 API requests | Sliding Window (User ID) |
| **Premium User** | 300 API requests | Sliding Window (User ID) |
| **Fleet B2B** | 1000 API requests | Leaky Bucket (API Key) |
| **Internal Services** | Unlimited | mTLS Network Policy |

*Headers included in response:* `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`.

---

## Deliverable 11 — Security

* **JWT Structure:** Header, Payload (`sub`, `role`, `scopes`, `exp`, `iat`), Signature (RS256).
* **Refresh Tokens:** Stored as `SHA-256` hashes in DB. Rotation on every use (prevents replay).
* **Scopes:** Granular strings (e.g., `read:station`, `write:fleet`).
* **RBAC:** Enforced at API Gateway via OPA (Open Policy Agent) or native Kong plugins mapping JWT roles to routes.
* **API Keys:** Passed via `X-API-Key` header. Hashed using `bcrypt` before DB storage.
* **Replay Protection:** Telemetry endpoint requires `X-Request-Nonce` (UUID) and `X-Request-Timestamp`. Server rejects if timestamp is >60s old or nonce was seen before (checked via Redis SETEX).
* **Idempotency Keys:** Required for `POST /v1/auth/verify-otp` and `POST /v1/telemetry` (via `batch_id`) to prevent duplicate database writes on network retries.

---

## Deliverable 12 — OpenAPI 3.1 Specification

```yaml
openapi: 3.1.0
info:
  title: FuelIQ API
  version: 1.0.0
  description: Real-time fuel and queue intelligence API.
servers:
  - url: https://api.fueliq.io/v1
tags:
  - name: Predictions
    description: Core queue and time prediction endpoints.
paths:
  /predictions/batch:
    post:
      tags: [Predictions]
      summary: Get Total Trip Time for multiple stations
      operationId: getBatchPredictions
      security:
        - BearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/BatchPredictionRequest'
      responses:
        '200':
          description: Successful prediction
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/BatchPredictionResponse'
        '400':
          $ref: '#/components/responses/ValidationError'
        '503':
          $ref: '#/components/responses/PredictionUnavailable'

components:
  securitySchemes:
    BearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT

  schemas:
    Coordinates:
      type: object
      required: [lat, lon]
      properties:
        lat:
          type: number
          format: double
          example: 28.4595
          minimum: -90
          maximum: 90
        lon:
          type: number
          format: double
          example: 77.0266
          minimum: -180
          maximum: 180

    BatchPredictionRequest:
      type: object
      required: [origin, station_ids]
      properties:
        origin:
          $ref: '#/components/schemas/Coordinates'
        station_ids:
          type: array
          items:
            type: string
            format: uuid
          minItems: 1
          maxItems: 10
        vehicle_id:
          type: string
          format: uuid
          description: Required for accurate refuel time calculation.

    PredictionResult:
      type: object
      properties:
        station_id:
          type: string
          format: uuid
        drive_time_secs:
          type: integer
          example: 600
        queue_time_secs:
          type: integer
          example: 1200
        refuel_time_secs:
          type: integer
          example: 300
        total_time_secs:
          type: integer
          example: 2100
        confidence:
          type: number
          format: float
          example: 0.85
          minimum: 0
          maximum: 1

    BatchPredictionResponse:
      type: object
      properties:
        predictions:
          type: array
          items:
            $ref: '#/components/schemas/PredictionResult'

    ErrorDetail:
      type: object
      properties:
        field:
          type: string
          example: "station_ids[0]"
        code:
          type: string
          example: "INVALID_UUID"
        message:
          type: string
          example: "Must be a valid UUID v4"

  responses:
    ValidationError:
      description: Validation failed
      content:
        application/json:
          schema:
            type: object
            properties:
              type:
                type: string
                example: "https://api.fueliq.io/errors/validation"
              title:
                type: string
                example: "Validation Error"
              status:
                type: integer
                example: 400
              errors:
                type: array
                items:
                  $ref: '#/components/schemas/ErrorDetail'
    PredictionUnavailable:
      description: Prediction engine temporarily down
      content:
        application/json:
          schema:
            type: object
            properties:
              type:
                type: string
                example: "https://api.fueliq.io/errors/prediction-unavailable"
              title:
                type: string
                example: "Prediction Unavailable"
              status:
                type: integer
                example: 503
```

---

## Deliverable 13 — Sample Requests

### Request: `POST /v1/predictions/batch`
```json
{
  "origin": {
    "lat": 28.4594965,
    "lon": 77.0266273
  },
  "station_ids": [
    "550e8400-e29b-41d4-a716-446655440000",
    "550e8400-e29b-41d4-a716-446655440001"
  ],
  "vehicle_id": "123e4567-e89b-12d3-a456-426614174000"
}
```

### Response: `200 OK`
```json
{
  "predictions": [
    {
      "station_id": "550e8400-e29b-41d4-a716-446655440000",
      "drive_time_secs": 540,
      "queue_time_secs": 900,
      "refuel_time_secs": 300,
      "total_time_secs": 1740,
      "confidence": 0.92
    },
    {
      "station_id": "550e8400-e29b-41d4-a716-446655440001",
      "drive_time_secs": 300,
      "queue_time_secs": 2400,
      "refuel_time_secs": 300,
      "total_time_secs": 3000,
      "confidence": 0.65
    }
  ]
}
```

### Edge Case Request: `POST /v1/predictions/batch` (Invalid UUID)
```json
{
  "origin": {"lat": 28.45, "lon": 77.02},
  "station_ids": ["not-a-uuid"]
}
```
### Edge Case Response: `400 Bad Request`
```json
{
  "type": "https://api.fueliq.io/errors/validation",
  "title": "Validation Error",
  "status": 400,
  "errors": [
    {
      "field": "station_ids[0]",
      "code": "INVALID_UUID",
      "message": "Must be a valid UUID v4"
    }
  ]
}
```

---

## Deliverable 14 — Database Migration Strategy

* **Tooling:** `golang-migrate` for core Postgres schema. Custom scripts for TimescaleDB hypertable creation.
* **Versioning:** Sequential numeric prefixes (`000001_init_roles.up.sql`, `000001_init_roles.down.sql`).
* **Rollback:** Every `up` migration must have an idempotent `down` migration.
* **Zero-Downtime Migrations:**
  * **Adding Columns:** Add as nullable or with a default value. Never add a `NOT NULL` column without a default in a live table.
  * **Renaming Columns:** Create new column -> Dual-write to both -> Backfill data -> Update app to read new column -> Drop old column (requires 2 release cycles).
* **Seed Data:** `000002_seed_operators.up.sql` contains `INSERT INTO station_operators (id, name) VALUES ...` to pre-populate Adani, IOCL, etc.
* **Reference Data:** Enums (`fuel_type`, `vehicle_class`) are managed via migrations, not app code.

---

## Deliverable 15 — Performance

* **Connection Pooling:** `PgBouncer` deployed as a sidecar or central pooler in K8s. Mode: `transaction` pooling. Max connections: 100 (DB) -> PgBouncer scales to 5000 transient client connections.
* **Caching:**
  * Redis `GET` for `station:{id}:details` (TTL: 24h).
  * Redis `SETEX` for `prediction:{origin_hash}:{station_id}` (TTL: 60s).
* **Pagination:** Cursor-based pagination for lists (e.g., `?after_id=uuid&limit=20`) to prevent slow `OFFSET` queries on large tables.
* **Search Optimization:** `stations.nearby` uses `ST_DWithin` with a bounding box filter first (`lat BETWEEN X AND Y AND lon BETWEEN A AND B`) before applying the expensive GiST distance calculation to narrow the dataset.
* **Read Replicas:** Analytics endpoints (`GET /v1/fleet/analytics/*`) route to Postgres Read Replicas via K8s `Service` definitions.
* **Bulk Operations:** Telemetry ingestion uses `COPY` protocol or batch `INSERT` (up to 500 rows per query) in the Visit Aggregator to reduce DB round-trips.

---

## Deliverable 16 — Testing Strategy

* **Unit Testing:** Test pure functions (e.g., Haversine math, validation regex, Time calculation logic) using standard Go/Python test frameworks. Mock all I/O.
* **Integration Testing:** Use `Testcontainers` to spin up a real Postgres + Redis instance in CI. Run actual SQL migrations and test API handlers against real DB state.
* **API Contract Testing:** Use `Pact` to ensure the mobile client expectations match the backend API responses. Breaks build if backend changes response schema without updating Pact contract.
* **Load Testing:** `k6` scripts simulating 10,000 concurrent users opening the app (triggering nearby + batch predictions). Target: P99 latency < 2s.
* **Database Testing:** Specific tests for TimescaleDB partitioning logic (e.g., inserting data across partition boundaries, ensuring `INSERT` speed doesn't degrade as table grows to 100M rows).
* **Migration Testing:** CI pipeline runs `up` migration, inserts dummy data, runs `down` migration, and asserts the schema is clean. Ensures rollbacks are safe.