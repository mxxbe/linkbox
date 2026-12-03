import {
    Area,
    Bar,
    CartesianGrid,
    ComposedChart,
    Legend,
    Line,
    ResponsiveContainer,
    Tooltip,
    XAxis,
    YAxis,
} from 'recharts';

import type { Point } from '../../types/monitoring';

export default function ResponseChart({ series, range }: { series: Point[]; range: string }) {
    const label = (iso: string) => {
        const date = new Date(iso);

        return range === '7d'
            ? date.toLocaleDateString('de-DE', { weekday: 'short', day: '2-digit' })
            : date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' });
    };

    if (!series.some((point) => point.avg !== null)) {
        return <p className="py-8 text-center text-sm text-zinc-500">In diesem Zeitraum kam keine Antwort an.</p>;
    }

    return (
        <ResponsiveContainer width="100%" height={260}>
            <ComposedChart data={series} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" />
                <XAxis dataKey="t" tickFormatter={label} minTickGap={32} fontSize={12} />
                <YAxis yAxisId="ms" tickFormatter={(value: number) => `${value} ms`} width={72} fontSize={12} />
                <YAxis yAxisId="failed" orientation="right" hide domain={[0, (max: number) => Math.max(max * 4, 4)]} />
                <Tooltip
                    labelFormatter={(iso) => (typeof iso === 'string' ? new Date(iso).toLocaleString('de-DE') : '')}
                    formatter={(value, name) =>
                        name === 'Fehlgeschlagen' ? [value, name] : [`${Number(value)} ms`, name]
                    }
                />
                <Legend iconType="plainline" wrapperStyle={{ fontSize: 12 }} />
                <Bar yAxisId="failed" dataKey="failed" name="Fehlgeschlagen" fill="#dc2626" isAnimationActive={false} />
                <Area
                    yAxisId="ms"
                    dataKey="avg"
                    name="Ø"
                    stroke="#2563eb"
                    fill="#2563eb"
                    fillOpacity={0.12}
                    connectNulls={false}
                    isAnimationActive={false}
                />
                <Line
                    yAxisId="ms"
                    dataKey="p99"
                    name="p99"
                    stroke="#f59e0b"
                    strokeDasharray="4 3"
                    dot={false}
                    connectNulls={false}
                    isAnimationActive={false}
                />
            </ComposedChart>
        </ResponsiveContainer>
    );
}
