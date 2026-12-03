import { Form, Head, Link, usePoll } from '@inertiajs/react';

import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import { ms, type Stats } from '../../types/monitoring';

interface Check {
    id: number;
    ok: boolean;
    status_code: number | null;
    response_ms: number | null;
    error: string | null;
    created_at: string;
}

interface Props {
    link: { id: number; name: string; url: string };
    stats: Stats;
    checks: Check[];
}

export default function Show({ link, stats, checks }: Props) {
    usePoll(15000, { only: ['stats', 'checks'] });

    const slowest = Math.max(1, ...checks.map((check) => check.response_ms ?? 0));

    return (
        <AppLayout>
            <Head title={link.name} />

            <Link href="/dashboard" className="text-sm underline">
                ← Zurück
            </Link>

            <div className="mt-3 mb-6 flex items-start justify-between gap-4">
                <div>
                    <h1 className="flex items-center gap-3 text-2xl font-semibold">
                        {link.name} <StatusBadge up={stats.up} />
                    </h1>
                    <a href={link.url} target="_blank" rel="noreferrer" className="text-sm text-zinc-500 underline">
                        {link.url}
                    </a>
                </div>
                <Form
                    action={`/links/${link.id}`}
                    method="delete"
                    onBefore={() => window.confirm('Diesen Link und alle Prüfungen löschen?')}
                >
                    <button type="submit" className="text-sm text-red-600 underline">
                        Löschen
                    </button>
                </Form>
            </div>

            <dl className="mb-8 grid grid-cols-2 gap-3 sm:grid-cols-4">
                {[
                    ['Letzte', ms(stats.last_ms)],
                    ['Ø 24 h', ms(stats.avg_ms)],
                    ['p99 24 h', ms(stats.p99_ms)],
                    ['Uptime 24 h', stats.uptime_pct === null ? '–' : `${stats.uptime_pct} %`],
                ].map(([label, value]) => (
                    <div key={label} className="rounded-lg border border-zinc-200 bg-white p-3">
                        <dt className="text-xs text-zinc-500">{label}</dt>
                        <dd className="text-lg font-semibold tabular-nums">{value}</dd>
                    </div>
                ))}
            </dl>

            <h2 className="mb-2 font-medium">Letzte {checks.length} Prüfungen</h2>
            <div className="overflow-x-auto rounded-lg border border-zinc-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-zinc-200 text-zinc-500">
                        <tr>
                            <th className="px-3 py-2 font-medium">Zeit</th>
                            <th className="px-3 py-2 font-medium">Ergebnis</th>
                            <th className="px-3 py-2 font-medium">Antwortzeit</th>
                        </tr>
                    </thead>
                    <tbody>
                        {checks.map((check) => (
                            <tr key={check.id} className="border-b border-zinc-100 last:border-0">
                                <td className="px-3 py-2 whitespace-nowrap">
                                    {new Date(check.created_at).toLocaleString('de-DE')}
                                </td>
                                <td className="px-3 py-2">
                                    <StatusBadge up={check.ok} />{' '}
                                    <span className="text-zinc-500">{check.status_code ?? check.error}</span>
                                </td>
                                <td className="px-3 py-2">
                                    <div className="flex items-center gap-2">
                                        <div
                                            className="h-2 rounded bg-zinc-800"
                                            style={{ width: `${((check.response_ms ?? 0) / slowest) * 120}px` }}
                                        />
                                        <span className="tabular-nums">{ms(check.response_ms)}</span>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}
