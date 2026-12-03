export default function Sparkline({ values }: { values: (number | null)[] }) {
    const width = 96;
    const height = 28;
    const known = values.filter((value): value is number => value !== null);

    if (known.length < 2) {
        return <span className="text-zinc-400">–</span>;
    }

    const top = Math.max(...known);
    const bottom = Math.min(...known);
    const span = Math.max(top - bottom, 1);
    const x = (index: number) => (index / (values.length - 1)) * width;
    const y = (value: number) => height - 3 - ((value - bottom) / span) * (height - 6);

    const segments: string[] = [];
    let current = '';
    values.forEach((value, index) => {
        if (value === null) {
            if (current) {
                segments.push(current);
            }
            current = '';
            return;
        }
        current += `${current ? 'L' : 'M'}${x(index).toFixed(1)},${y(value).toFixed(1)}`;
    });
    if (current) {
        segments.push(current);
    }

    return (
        <svg
            width={width}
            height={height}
            role="img"
            aria-label="Antwortzeit der letzten 24 Stunden"
            className="inline-block"
        >
            {segments.map((d) => (
                <path key={d} d={d} fill="none" stroke="#2563eb" strokeWidth={1.5} />
            ))}
        </svg>
    );
}
