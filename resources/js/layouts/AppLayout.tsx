import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface SharedProps {
    name: string;
    user: { id: number; name: string; email: string } | null;
    [key: string]: unknown;
}

export default function AppLayout({ children }: { children: ReactNode }) {
    const { name, user } = usePage<SharedProps>().props;

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900">
            <header className="border-b border-zinc-200 bg-white">
                <div className="mx-auto flex max-w-4xl items-center justify-between px-6 py-3">
                    <nav className="flex items-center gap-5 text-sm">
                        <Link href="/dashboard" className="font-semibold">
                            {name}
                        </Link>
                        {user && (
                            <Link href="/status-pages" className="text-zinc-600 hover:text-zinc-900">
                                Status-Seiten
                            </Link>
                        )}
                    </nav>
                    {user && (
                        <div className="flex items-center gap-4 text-sm">
                            <span className="text-zinc-500">{user.name}</span>
                            <Form action="/logout" method="post">
                                <button type="submit" className="underline">
                                    Abmelden
                                </button>
                            </Form>
                        </div>
                    )}
                </div>
            </header>
            <main className="mx-auto max-w-4xl px-6 py-8">{children}</main>
        </div>
    );
}
