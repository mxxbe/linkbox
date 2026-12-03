interface Props {
    label: string;
    name: string;
    type?: string;
    error?: string;
    autoComplete?: string;
    placeholder?: string;
    defaultValue?: string;
}

export default function Field({ label, name, type = 'text', error, autoComplete, placeholder, defaultValue }: Props) {
    return (
        <div>
            <label htmlFor={name} className="mb-1 block text-sm font-medium">
                {label}
            </label>
            <input
                id={name}
                name={name}
                type={type}
                autoComplete={autoComplete}
                placeholder={placeholder}
                defaultValue={defaultValue}
                className="w-full rounded border border-zinc-300 px-3 py-2"
            />
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}
