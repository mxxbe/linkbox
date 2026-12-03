import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

import type { Bin } from '../../types/monitoring';

export default function Histogram({ bins }: { bins: Bin[] }) {
    return (
        <ResponsiveContainer width="100%" height={200}>
            <BarChart data={bins} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e4e4e7" vertical={false} />
                <XAxis dataKey="label" fontSize={10} interval={0} tickMargin={4} />
                <YAxis allowDecimals={false} width={32} fontSize={12} />
                <Tooltip
                    formatter={(value) => [value, 'Prüfungen']}
                    labelFormatter={(label) => (typeof label === 'string' ? `${label} ms` : '')}
                />
                <Bar dataKey="count" fill="#52525b" radius={[3, 3, 0, 0]} isAnimationActive={false} />
            </BarChart>
        </ResponsiveContainer>
    );
}
