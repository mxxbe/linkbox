export default function StatusBadge({ up }: { up: boolean | null }) {
    if (up === null) {
        return <span className="rounded bg-zinc-200 px-2 py-0.5 text-xs text-zinc-700">wartet</span>;
    }

    return up ? (
        <span className="rounded bg-green-100 px-2 py-0.5 text-xs text-green-800">up</span>
    ) : (
        <span className="rounded bg-red-100 px-2 py-0.5 text-xs text-red-800">down</span>
    );
}
