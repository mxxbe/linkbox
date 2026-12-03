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
            <ul className="mt-3 grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:grid-cols-5">
                {parts.map((part) => (
                    <li key={part.key} className="flex items-center gap-2">
                        <span className={`inline-block size-2.5 rounded-sm ${part.color}`} />
                        <span className="text-zinc-500">{part.label}</span>
                        <span className="tabular-nums">{phases[part.key]} ms</span>
                    </li>
                ))}
            </ul>
        </div>
    );
}
