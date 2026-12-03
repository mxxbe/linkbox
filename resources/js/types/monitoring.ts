export interface Stats {
    checks: number;
    up: boolean | null;
    last_ms: number | null;
    avg_bytes: number | null;
    avg_ms: number | null;
    p99_ms: number | null;
    uptime_pct: number | null;
    last_check: string | null;
}

export interface Point {
    t: string;
    checks: number;
    failed: number;
    avg: number | null;
    p99: number | null;
    max: number | null;
}

export interface Bin {
    label: string;
    count: number;
}

export interface Phases {
    dns: number;
    connect: number;
    tls: number;
    wait: number;
    download: number;
    samples: number;
}

export interface Incident {
    start: string;
    end: string | null;
    seconds: number;
    checks: number;
    reason: string;
}

export interface Check {
    id: number;
    ok: boolean;
    status_code: number | null;
    response_ms: number | null;
    ttfb_ms: number | null;
    size_bytes: number | null;
    redirects: number;
    protocol: string | null;
    server: string | null;
    tls_expires_at: string | null;
    error: string | null;
    remote_ip: string | null;
    tls_version: string | null;
    tls_issuer: string | null;
    content_type: string | null;
    content_encoding: string | null;
    cache_status: string | null;
    final_url: string | null;
    title: string | null;
    created_at: string;
}

export const INTERVALS = [60, 300, 900, 1800, 3600];

export const intervalLabel = (seconds: number) => {
    if (seconds === 60) {
        return 'jede Minute';
    }

    return seconds < 3600 ? `alle ${seconds / 60} Min.` : `alle ${seconds / 3600} Std.`;
};

export const ms = (value: number | null) => (value === null ? '–' : `${value} ms`);

export const bytes = (value: number | null) => {
    if (value === null) {
        return '–';
    }

    return value < 1024
        ? `${value} B`
        : value < 1024 * 1024
          ? `${(value / 1024).toFixed(1)} KB`
          : `${(value / 1024 / 1024).toFixed(1)} MB`;
};

export const duration = (seconds: number) => {
    if (seconds < 60) {
        return `${seconds} s`;
    }
    if (seconds < 3600) {
        return `${Math.round(seconds / 60)} min`;
    }

    return `${Math.floor(seconds / 3600)} h ${Math.round((seconds % 3600) / 60)} min`;
};

export const daysUntil = (iso: string) => Math.floor((new Date(iso).getTime() - Date.now()) / 86_400_000);
