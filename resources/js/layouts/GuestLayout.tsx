import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function GuestLayout({ title, children }: { title: string; children: ReactNode }) {
    const { name } = usePage<{ name: string }>().props;

    return (
        <div className="flex min-h-screen items-center justify-center bg-zinc-50 px-6 text-zinc-900">
            <div className="w-full max-w-sm rounded-lg border border-zinc-200 bg-white p-6 shadow-sm">
                <p className="mb-1 text-sm text-zinc-500">{name}</p>
                <h1 className="mb-6 text-xl font-semibold">{title}</h1>
                {children}
            </div>
        </div>
    );
}
