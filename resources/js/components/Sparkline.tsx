export default function Sparkline({ values: all }: { values: (number | null)[] }) {
    // Start where the data starts, so a new link does not draw a hairline at the right edge.
    const first = all.findIndex((value) => value !== null);
    const values = first === -1 ? [] : all.slice(first);
    const width = 96;
    const height = 28;
    const known = values.filter((value): value is number => value !== null);

    if (known.length === 0) {
        return <span className="text-zinc-400">–</span>;
    }

    const top = Math.max(...known);
    const bottom = Math.min(...known);
    const span = Math.max(top - bottom, 1);
    const x = (index: number) => (values.length > 1 ? (index / (values.length - 1)) * width : width / 2);
    const y = (value: number) => height - 3 - ((value - bottom) / span) * (height - 6);

    const runs: { index: number; value: number }[][] = [];
    let run: { index: number; value: number }[] = [];
    values.forEach((value, index) => {
        if (value === null) {
            if (run.length) {
                runs.push(run);
            }
            run = [];
            return;
        }
        run.push({ index, value });
    });
    if (run.length) {
        runs.push(run);
    }

    return (
        <svg
            width={width}
            height={height}
            role="img"
            aria-label="Antwortzeit der letzten 24 Stunden"
            className="inline-block"
        >
            {runs.map((points) =>
                points.length === 1 ? (
                    <circle
                        key={points[0].index}
                        cx={x(points[0].index)}
                        cy={y(points[0].value)}
                        r={1.5}
                        fill="#2563eb"
                    />
                ) : (
                    <path
                        key={points[0].index}
                        d={points
                            .map((p, i) => `${i ? 'L' : 'M'}${x(p.index).toFixed(1)},${y(p.value).toFixed(1)}`)
                            .join('')}
                        fill="none"
                        stroke="#2563eb"
                        strokeWidth={1.5}
                    />
                ),
            )}
        </svg>
    );
}
