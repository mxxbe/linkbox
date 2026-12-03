import { INTERVALS, intervalLabel } from '../types/monitoring';

interface Props {
    defaultValue?: number;
    options?: number[];
    error?: string;
}

export default function IntervalSelect({ defaultValue = 60, options = INTERVALS, error }: Props) {
    return (
        <div>
            <label htmlFor="interval" className="mb-1 block text-sm font-medium">
                Prüfung
            </label>
            <select
                id="interval"
                name="interval"
                defaultValue={defaultValue}
                className="w-full rounded border border-zinc-300 bg-white px-3 py-2"
            >
                {options.map((seconds) => (
                    <option key={seconds} value={seconds}>
                        {intervalLabel(seconds)}
                    </option>
                ))}
            </select>
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}
