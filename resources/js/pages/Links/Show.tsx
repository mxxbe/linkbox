import { Form, Head, Link, usePoll } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Histogram from '../../components/charts/Histogram';
import PhasesBar from '../../components/charts/PhasesBar';
import ResponseChart from '../../components/charts/ResponseChart';
import UptimeStrip from '../../components/charts/UptimeStrip';
import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import {
    bytes,
    daysUntil,
    duration,
    intervalLabel,
    ms,
    type Bin,
    type Check,
    type Incident,
    type Phases,
    type Point,
    type Stats,
} from '../../types/monitoring';

interface Props {
    link: { id: number; name: string; url: string; interval_seconds: number };
    range: string;
    ranges: string[];
    stats: Stats;
    series: Point[];
    histogram: Bin[];
    phases: Phases;
    incidents: Incident[];
    latest: Check | null;
    checks: Check[];
}

function Card({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="rounded-lg border border-zinc-200 bg-white p-3">
            <dt className="text-xs text-zinc-500">{label}</dt>
            <dd className="text-lg font-semibold tabular-nums">{children}</dd>
        </div>
    );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="mb-8">
            <h2 className="mb-2 font-medium">{title}</h2>
            <div className="rounded-lg border border-zinc-200 bg-white p-4">{children}</div>
        </section>
    );
}

export default function Show({
    link,
    range,
    ranges,
    stats,
    series,
    histogram,
    phases,
    incidents,
    latest,
    checks,
}: Props) {
    usePoll(15000, { only: ['stats', 'series', 'histogram', 'phases', 'incidents', 'latest', 'checks'] });

    const certDays = latest?.tls_expires_at ? daysUntil(latest.tls_expires_at) : null;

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
                    <p className="text-sm text-zinc-500">Prüfung: {intervalLabel(link.interval_seconds)}</p>
                </div>
                <div className="flex items-center gap-4 text-sm">
                    <Link href={`/links/${link.id}/edit`} className="underline">
                        Bearbeiten
                    </Link>
                    <Form
                        action={`/links/${link.id}`}
                        method="delete"
                        onBefore={() => window.confirm('Diesen Link und alle Prüfungen löschen?')}
                    >
                        <button type="submit" className="text-red-600 underline">
                            Löschen
                        </button>
                    </Form>
                </div>
            </div>

            <nav
                className="mb-4 inline-flex overflow-hidden rounded border border-zinc-300 bg-white text-sm"
                aria-label="Zeitraum"
            >
                {ranges.map((key) => (
                    <Link
                        key={key}
                        href={`/links/${link.id}?range=${key}`}
                        preserveScroll
                        preserveState
                        aria-current={key === range ? 'true' : undefined}
                        className={`px-3 py-1 ${key === range ? 'bg-zinc-900 text-white' : 'hover:bg-zinc-100'}`}
                    >
                        {key}
                    </Link>
                ))}
            </nav>

            <dl className="mb-8 grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-6">
                <Card label="Letzte">{ms(stats.last_ms)}</Card>
                <Card label={`Ø ${range}`}>{ms(stats.avg_ms)}</Card>
                <Card label={`p99 ${range}`}>{ms(stats.p99_ms)}</Card>
                <Card label={`Uptime ${range}`}>{stats.uptime_pct === null ? '–' : `${stats.uptime_pct} %`}</Card>
                <Card label="Ø Antwortgröße">{bytes(stats.avg_bytes)}</Card>
                <Card label="Prüfungen">{stats.checks}</Card>
            </dl>

            <Section title="Verfügbarkeit">
                <UptimeStrip series={series} />
                <p className="mt-2 text-xs text-zinc-500">
                    Grün: alles ok · Gelb: teilweise Fehler · Rot: ausgefallen · Grau: keine Daten
                </p>
            </Section>

            <Section title="Antwortzeit">
                <ResponseChart series={series} range={range} />
            </Section>

            <div className="grid gap-x-6 lg:grid-cols-2">
                <Section title="Verteilung der Antwortzeiten (ms)">
                    <Histogram bins={histogram} />
                </Section>

                <Section title="Wo geht die Zeit hin? (Ø)">
                    <PhasesBar phases={phases} />
                </Section>
            </div>

            <Section title="Verbindung">
                {latest ? (
                    <dl className="grid grid-cols-2 gap-x-6 gap-y-3 text-sm sm:grid-cols-4">
                        {[
                            ['Protokoll', latest.protocol],
                            ['Server', latest.server],
                            ['IP-Adresse', latest.remote_ip],
                            ['TLS', [latest.tls_version, latest.tls_issuer].filter(Boolean).join(' · ') || null],
                            ['Inhalt', latest.content_type],
                            ['Kompression', latest.content_encoding],
                            ['Cache', latest.cache_status],
                            ['Weiterleitungen', String(latest.redirects)],
                        ].map(([label, value]) => (
                            <div key={label}>
                                <dt className="text-zinc-500">{label}</dt>
                                <dd className="break-words">{value ?? '–'}</dd>
                            </div>
                        ))}
                        <div>
                            <dt className="text-zinc-500">TLS-Zertifikat</dt>
                            <dd className={certDays !== null && certDays < 14 ? 'font-medium text-red-600' : ''}>
                                {certDays === null ? '–' : `noch ${certDays} Tage`}
                            </dd>
                        </div>
                        {latest.title && (
                            <div className="col-span-2 sm:col-span-4">
                                <dt className="text-zinc-500">Seitentitel</dt>
                                <dd className="break-words">{latest.title}</dd>
                            </div>
                        )}
                        {latest.final_url && (
                            <div className="col-span-2 sm:col-span-4">
                                <dt className="text-zinc-500">Landet nach Weiterleitung auf</dt>
                                <dd className="break-all">{latest.final_url}</dd>
                            </div>
                        )}
                    </dl>
                ) : (
                    <p className="text-sm text-zinc-500">Noch keine Prüfung.</p>
                )}
            </Section>

            <Section title={`Ausfälle (${range})`}>
                {incidents.length === 0 ? (
                    <p className="text-sm text-zinc-500">Keine Ausfälle in diesem Zeitraum.</p>
                ) : (
                    <ul className="divide-y divide-zinc-100 text-sm">
                        {incidents.map((incident) => (
                            <li key={incident.start} className="flex flex-wrap items-center justify-between gap-2 py-2">
                                <span>
                                    {new Date(incident.start).toLocaleString('de-DE')} · {incident.reason}
                                </span>
                                <span className="text-zinc-500">
                                    {incident.end === null ? (
                                        <strong className="text-red-600">
                                            läuft noch · {duration(incident.seconds)}
                                        </strong>
                                    ) : (
                                        duration(incident.seconds)
                                    )}{' '}
                                    · {incident.checks} Prüfungen
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
            </Section>

            <Section title={`Letzte ${checks.length} Prüfungen`}>
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-zinc-200 text-zinc-500">
                            <tr>
                                <th className="py-2 pr-3 font-medium">Zeit</th>
                                <th className="py-2 pr-3 font-medium">Ergebnis</th>
                                <th className="py-2 pr-3 text-right font-medium">Antwort</th>
                                <th className="py-2 pr-3 text-right font-medium whitespace-nowrap">Erstes Byte</th>
                                <th className="py-2 text-right font-medium">Größe</th>
                            </tr>
                        </thead>
                        <tbody>
                            {checks.map((check) => (
                                <tr key={check.id} className="border-b border-zinc-100 last:border-0">
                                    <td className="py-2 pr-3 whitespace-nowrap">
                                        {new Date(check.created_at).toLocaleString('de-DE')}
                                    </td>
                                    <td className="py-2 pr-3">
                                        <StatusBadge up={check.ok} />{' '}
                                        <span className="text-zinc-500">{check.status_code ?? check.error}</span>
                                    </td>
                                    <td className="py-2 pr-3 text-right tabular-nums">{ms(check.response_ms)}</td>
                                    <td className="py-2 pr-3 text-right tabular-nums">{ms(check.ttfb_ms)}</td>
                                    <td className="py-2 text-right tabular-nums">{bytes(check.size_bytes)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </Section>
        </AppLayout>
    );
}
