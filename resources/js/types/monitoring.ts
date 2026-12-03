export interface Stats {
    checks: number;
    up: boolean | null;
    last_ms: number | null;
    avg_ms: number | null;
    p99_ms: number | null;
    uptime_pct: number | null;
    last_check: string | null;
}

export const ms = (value: number | null) => (value === null ? '–' : `${value} ms`);
