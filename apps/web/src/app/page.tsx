export default function HomePage() {
  const isDev = process.env.NODE_ENV === "development";
  const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

  return (
    <main className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-emerald-950 flex items-center justify-center p-6">
      <div className="text-center max-w-2xl">
        {/* Logo mark */}
        <div className="inline-flex items-center justify-center w-20 h-20 rounded-2xl bg-emerald-500/20 border border-emerald-500/30 mb-8 mx-auto">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            className="w-10 h-10 text-emerald-400"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M3 12a9 9 0 1 0 18 0 9 9 0 0 0-18 0" />
            <path d="M12 8v4l3 3" />
          </svg>
        </div>

        {/* Headline */}
        <h1 className="text-5xl font-bold text-white mb-4 tracking-tight">
          Fuel<span className="text-emerald-400">IQ</span>
        </h1>

        <p className="text-xl text-slate-300 mb-3 leading-relaxed">
          Real-Time CNG Queue Intelligence
        </p>

        <p className="text-base text-slate-500 mb-10">
          Delhi NCR · Gurgaon First · Launching Soon
        </p>

        {/* Status badges */}
        <div className="flex flex-wrap items-center justify-center gap-3 mb-10">
          <span className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm font-medium">
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
            Milestone 0 Complete
          </span>
          <span className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-800 border border-slate-700 text-slate-400 text-sm">
            Backend API: Go + pgx + Redis
          </span>
          <span className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-800 border border-slate-700 text-slate-400 text-sm">
            DB: PostgreSQL + PostGIS
          </span>
        </div>

        {/* Dev info panel */}
        {isDev && (
          <div className="mt-4 p-4 rounded-xl bg-slate-900/60 border border-slate-700/60 text-left text-xs font-mono text-slate-500 space-y-1">
            <p className="text-slate-400 font-semibold mb-2">
              ⚙ Dev Environment
            </p>
            <p>
              API URL:{" "}
              <a
                href={`${apiUrl}/v1/health`}
                target="_blank"
                rel="noreferrer"
                className="text-emerald-400 hover:underline"
              >
                {apiUrl}/v1/health
              </a>
            </p>
            <p>NODE_ENV: {process.env.NODE_ENV}</p>
          </div>
        )}
      </div>
    </main>
  );
}
