import type { Phases } from '../../types/monitoring';

const parts = [
    { key: 'dns', label: 'DNS', color: 'bg-sky-400' },
    { key: 'connect', label: 'Verbindung', color: 'bg-indigo-400' },
    { key: 'tls', label: 'TLS', color: 'bg-violet-400' },
    { key: 'wait', label: 'Server-Wartezeit', color: 'bg-amber-400' },
    { key: 'download', label: 'Download', color: 'bg-emerald-400' },
] as const;

export default function PhasesBar({ phases }: { phases: Phases }) {
    const total = parts.reduce((sum, part) => sum + phases[part.key], 0);

    if (phases.samples === 0 || total === 0) {
        return <p className="text-sm text-zinc-500">Noch keine Messung mit Zeitaufteilung.</p>;
    }

    return (
        <div>
            <div className="flex h-6 overflow-hidden rounded">
                {parts.map((part) => (
                    <div
                        key={part.key}
                        className={part.color}
                        style={{ width: `${(phases[part.key] / total) * 100}%` }}
                        title={`${part.label}: ${phases[part.key]} ms`}
                    />
                ))}
            </div>
            <ul className="mt-4 flex flex-col gap-1.5 text-sm">
                {parts.map((part) => (
                    <li key={part.key} className="flex items-center gap-2">
                        <span className={`size-2.5 shrink-0 rounded-sm ${part.color}`} />
                        <span className="grow text-zinc-600">{part.label}</span>
                        <span className="tabular-nums">{phases[part.key]} ms</span>
                        <span className="w-10 text-right text-xs text-zinc-400 tabular-nums">
                            {Math.round((phases[part.key] / total) * 100)} %
                        </span>
                    </li>
                ))}
                <li className="mt-1 flex items-center gap-2 border-t border-zinc-100 pt-1.5 font-medium">
                    <span className="size-2.5 shrink-0" />
                    <span className="grow">Gesamt</span>
                    <span className="tabular-nums">{total} ms</span>
                    <span className="w-10" />
                </li>
            </ul>
        </div>
    );
}
