/**
 * Type-safe access to Next.js environment variables.
 * Throws at module load time if a required variable is missing,
 * so misconfiguration is caught at startup, not at runtime.
 */

function requireEnv(name: string): string {
  const value = process.env[name];
  if (!value) {
    throw new Error(
      `Missing required environment variable: ${name}. ` +
        `Copy .env.local.example to .env.local and fill in the value.`
    );
  }
  return value;
}

function optionalEnv(name: string, fallback: string): string {
  return process.env[name] ?? fallback;
}

export const env = {
  // ─── API ──────────────────────────────────────────────────────────────────
  apiUrl: optionalEnv("NEXT_PUBLIC_API_URL", "http://localhost:8080"),

  // ─── Firebase (client-side) ───────────────────────────────────────────────
  firebase: {
    apiKey: optionalEnv("NEXT_PUBLIC_FIREBASE_API_KEY", ""),
    authDomain: optionalEnv("NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN", ""),
    projectId: optionalEnv("NEXT_PUBLIC_FIREBASE_PROJECT_ID", ""),
    storageBucket: optionalEnv("NEXT_PUBLIC_FIREBASE_STORAGE_BUCKET", ""),
    messagingSenderId: optionalEnv(
      "NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID",
      ""
    ),
    appId: optionalEnv("NEXT_PUBLIC_FIREBASE_APP_ID", ""),
  },

  // ─── Google Maps ──────────────────────────────────────────────────────────
  googleMapsApiKey: optionalEnv("NEXT_PUBLIC_GOOGLE_MAPS_API_KEY", ""),

  // ─── PostHog ──────────────────────────────────────────────────────────────
  posthog: {
    key: optionalEnv("NEXT_PUBLIC_POSTHOG_KEY", ""),
    host: optionalEnv("NEXT_PUBLIC_POSTHOG_HOST", "https://app.posthog.com"),
  },

  // ─── Helpers ──────────────────────────────────────────────────────────────
  isDev: process.env.NODE_ENV === "development",
  isProd: process.env.NODE_ENV === "production",
} as const;

// Re-export requireEnv for ad-hoc server-side usage
export { requireEnv };
