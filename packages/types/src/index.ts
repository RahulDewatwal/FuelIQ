// Shared TypeScript types for the FuelIQ platform.
// Used by: apps/web (Next.js)
// Future: apps/mobile (React Native)

// ─── Coordinates ──────────────────────────────────────────────────────────────
export interface Coordinates {
  lat: number;
  lon: number;
}

// ─── Fuel Types ───────────────────────────────────────────────────────────────
export type FuelType = "CNG" | "PETROL" | "DIESEL" | "EV" | "HYDROGEN";

// ─── Vehicle ──────────────────────────────────────────────────────────────────
export type VehicleClass =
  | "AUTO_RICKSHAW"
  | "HATCHBACK"
  | "SEDAN"
  | "SUV"
  | "COMMERCIAL";

export interface Vehicle {
  id: string;
  userId: string;
  fuelType: FuelType;
  vehicleClass: VehicleClass;
  tankCapacityLiters: number | null;
  batteryCapacityKwh: number | null;
  isPrimary: boolean;
}

// ─── Station ──────────────────────────────────────────────────────────────────
export type StationStatus = "LOW" | "MEDIUM" | "HIGH"; // predicted queue level

export interface StationOperator {
  id: string;
  name: string;
  countryCode: string;
}

export interface Station {
  id: string;
  name: string;
  location: Coordinates;
  operatorId: string | null;
  numNozzles: number;
  fuelTypesAvailable: FuelType[];
  operatingHours: Record<string, string>;
  isActive: boolean;
  distanceMeters?: number;
}

// ─── Prediction ───────────────────────────────────────────────────────────────
export interface Prediction {
  stationId: string;
  driveTimeSecs: number;
  queueTimeSecs: number;
  refuelTimeSecs: number;
  totalTimeSecs: number;
  confidence: number; // 0.0 – 1.0
}

export interface StationWithPrediction extends Station {
  prediction: Prediction;
}

// ─── User ─────────────────────────────────────────────────────────────────────
export interface User {
  id: string;
  phone: string;
  fullName: string | null;
  email: string | null;
  isPhoneVerified: boolean;
  createdAt: string;
}

// ─── API Responses ────────────────────────────────────────────────────────────
export interface ApiMeta {
  total: number;
  limit: number;
  offset: number;
}

export interface ApiListResponse<T> {
  data: T[];
  meta: ApiMeta;
}

// ─── Error (RFC 7807) ─────────────────────────────────────────────────────────
export interface ProblemDetail {
  type: string;
  title: string;
  status: number;
  detail?: string;
  instance?: string;
  traceId?: string;
}

export interface FieldError {
  field: string;
  code: string;
  message: string;
}

export interface ValidationError extends ProblemDetail {
  errors: FieldError[];
}
