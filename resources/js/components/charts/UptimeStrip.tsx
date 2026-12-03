import type { Point } from '../../types/monitoring';

function color(point: Point) {
    if (point.checks === 0) {
        return 'bg-zinc-200';
    }
    if (point.failed === 0) {
        return 'bg-green-500';
    }

    return point.failed === point.checks ? 'bg-red-500' : 'bg-amber-400';
}

export default function UptimeStrip({ series }: { series: Point[] }) {
    return (
        <div className="flex h-8 gap-px" role="img" aria-label="Verfügbarkeit je Zeitabschnitt">
            {series.map((point) => (
                <div
                    key={point.t}
                    className={`min-w-px grow rounded-[1px] ${color(point)}`}
                    title={`${new Date(point.t).toLocaleString('de-DE')}: ${point.checks} Prüfungen, ${point.failed} fehlgeschlagen`}
                />
            ))}
        </div>
    );
}
