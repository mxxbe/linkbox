import { Form, Head, Link, usePoll } from '@inertiajs/react';

import Field from '../../components/Field';
import IntervalSelect from '../../components/IntervalSelect';
import Sparkline from '../../components/Sparkline';
import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import { intervalLabel, ms, type Stats } from '../../types/monitoring';

interface LinkRow {
    id: number;
    name: string;
    url: string;
    interval: number;
    stats: Stats;
    spark: (number | null)[];
}

export default function Index({ links }: { links: LinkRow[] }) {
    usePoll(15000, { only: ['links'] });

    return (
        <AppLayout>
            <Head title="Dashboard" />

            <Form
                action="/links"
                method="post"
                resetOnSuccess
                className="mb-8 grid gap-3 sm:grid-cols-[1fr_2fr_auto_auto]"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" name="name" placeholder="Meine Seite" error={errors.name} />
                        <Field label="URL" name="url" placeholder="https://example.com" error={errors.url} />
                        <IntervalSelect error={errors.interval} />
                        <button
                            type="submit"
                            disabled={processing}
                            className="self-start rounded bg-zinc-900 px-4 py-2 text-white disabled:opacity-50 sm:mt-6"
                        >
                            Überwachen
                        </button>
                    </>
                )}
            </Form>

            {links.length === 0 ? (
                <p className="text-zinc-500">
                    Noch keine Links. Füge oben einen hinzu, die erste Prüfung startet sofort.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-zinc-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-zinc-200 text-zinc-500">
                            <tr>
                                <th className="px-3 py-2 font-medium">Link</th>
                                <th className="px-3 py-2 font-medium">Status</th>
                                <th className="px-3 py-2 font-medium">24 h</th>
                                <th className="px-3 py-2 text-right font-medium">Letzte</th>
                                <th className="px-3 py-2 text-right font-medium">Ø 24 h</th>
                                <th className="px-3 py-2 text-right font-medium">p99 24 h</th>
                                <th className="px-3 py-2 text-right font-medium">Uptime</th>
                            </tr>
                        </thead>
                        <tbody>
                            {links.map((link) => (
                                <tr key={link.id} className="border-b border-zinc-100 last:border-0">
                                    <td className="px-3 py-2">
                                        <Link href={`/links/${link.id}`} className="font-medium underline">
                                            {link.name}
                                        </Link>
                                        <div className="max-w-64 truncate text-xs text-zinc-500">
                                            {link.url} · {intervalLabel(link.interval)}
                                        </div>
                                    </td>
                                    <td className="px-3 py-2">
                                        <StatusBadge up={link.stats.up} />
                                    </td>
                                    <td className="px-3 py-2">
                                        <Sparkline values={link.spark} />
                                    </td>
                                    <td className="px-3 py-2 text-right tabular-nums">{ms(link.stats.last_ms)}</td>
                                    <td className="px-3 py-2 text-right tabular-nums">{ms(link.stats.avg_ms)}</td>
                                    <td className="px-3 py-2 text-right tabular-nums">{ms(link.stats.p99_ms)}</td>
                                    <td className="px-3 py-2 text-right tabular-nums">
                                        {link.stats.uptime_pct === null ? '–' : `${link.stats.uptime_pct} %`}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
