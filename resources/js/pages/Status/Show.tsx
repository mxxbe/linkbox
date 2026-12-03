import { Head, usePoll } from '@inertiajs/react';

import UptimeStrip from '../../components/charts/UptimeStrip';
import StatusBadge from '../../components/StatusBadge';
import { ms, type Point } from '../../types/monitoring';

interface PublicLink {
    name: string;
    up: boolean | null;
    uptime_24h: number | null;
    uptime_7d: number | null;
    avg_ms: number | null;
    strip: Point[];
}

interface Props {
    status: {
        title: string;
        overall: 'operational' | 'partial' | 'outage' | 'unknown';
        links: PublicLink[];
        at: string;
    };
}

const banners = {
    operational: { text: 'Alle Systeme laufen', style: 'bg-green-50 border-green-200 text-green-900' },
    partial: { text: 'Teilweise Störung', style: 'bg-amber-50 border-amber-200 text-amber-900' },
    outage: { text: 'Größere Störung', style: 'bg-red-50 border-red-200 text-red-900' },
    unknown: { text: 'Noch keine Daten', style: 'bg-zinc-100 border-zinc-200 text-zinc-700' },
};

const pct = (value: number | null) => (value === null ? '–' : `${value} %`);

export default function Show({ status }: Props) {
    usePoll(60000, { only: ['status'] });

    const banner = banners[status.overall];

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900">
            <Head title={status.title} />
            <main className="mx-auto max-w-2xl px-6 py-10">
                <h1 className="mb-6 text-2xl font-semibold">{status.title}</h1>

                <div className={`mb-8 rounded-lg border px-4 py-3 font-medium ${banner.style}`}>{banner.text}</div>

                <ul className="flex flex-col gap-4">
                    {status.links.map((link) => (
                        <li key={link.name} className="rounded-lg border border-zinc-200 bg-white p-4">
                            <div className="mb-3 flex items-center justify-between gap-3">
                                <h2 className="font-medium">{link.name}</h2>
                                <StatusBadge up={link.up} />
                            </div>
                            <UptimeStrip series={link.strip} />
                            <div className="mt-1 flex justify-between text-xs text-zinc-400">
                                <span>vor 7 Tagen</span>
                                <span>jetzt</span>
                            </div>
                            <dl className="mt-3 grid grid-cols-3 gap-3 text-sm">
                                <div>
                                    <dt className="text-zinc-500">Uptime 24 h</dt>
                                    <dd className="tabular-nums">{pct(link.uptime_24h)}</dd>
                                </div>
                                <div>
                                    <dt className="text-zinc-500">Uptime 7 Tage</dt>
                                    <dd className="tabular-nums">{pct(link.uptime_7d)}</dd>
                                </div>
                                <div>
                                    <dt className="text-zinc-500">Ø Antwortzeit 24 h</dt>
                                    <dd className="tabular-nums">{ms(link.avg_ms)}</dd>
                                </div>
                            </dl>
                        </li>
                    ))}
                </ul>

                <p className="mt-8 text-xs text-zinc-400">
                    Stand {new Date(status.at).toLocaleTimeString('de-DE')} · aktualisiert sich jede Minute
                </p>
            </main>
        </div>
    );
}
