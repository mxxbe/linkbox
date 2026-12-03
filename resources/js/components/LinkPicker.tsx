interface Props {
    links: { id: number; name: string; url: string }[];
    selected: number[];
    onChange: (ids: number[]) => void;
    error?: string;
}

export default function LinkPicker({ links, selected, onChange, error }: Props) {
    const toggle = (id: number) =>
        onChange(selected.includes(id) ? selected.filter((value) => value !== id) : [...selected, id]);

    if (links.length === 0) {
        return <p className="text-sm text-zinc-500">Lege zuerst Links an, die du zeigen willst.</p>;
    }

    return (
        <fieldset>
            <legend className="mb-1 text-sm font-medium">Links auf dieser Seite</legend>
            <ul className="divide-y divide-zinc-100 rounded border border-zinc-300 bg-white">
                {links.map((link) => (
                    <li key={link.id}>
                        <label className="flex cursor-pointer items-center gap-3 px-3 py-2">
                            <input
                                type="checkbox"
                                checked={selected.includes(link.id)}
                                onChange={() => toggle(link.id)}
                            />
                            <span className="font-medium">{link.name}</span>
                            <span className="truncate text-xs text-zinc-500">{link.url}</span>
                        </label>
                    </li>
                ))}
            </ul>
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </fieldset>
    );
}
