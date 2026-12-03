import { Head, Link, useForm } from '@inertiajs/react';

import LinkPicker from '../../components/LinkPicker';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    page: { id: number; title: string; link_ids: number[] };
    links: { id: number; name: string; url: string }[];
}

export default function Edit({ page, links }: Props) {
    const form = useForm<{ title: string; link_ids: number[] }>({ title: page.title, link_ids: page.link_ids });

    return (
        <AppLayout>
            <Head title={`${page.title} bearbeiten`} />

            <Link href="/status-pages" className="text-sm underline">
                ← Zurück
            </Link>
            <h1 className="mt-3 mb-6 text-2xl font-semibold">Status-Seite bearbeiten</h1>

            <form
                className="flex max-w-lg flex-col gap-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put(`/status-pages/${page.id}`);
                }}
            >
                <div>
                    <label htmlFor="title" className="mb-1 block text-sm font-medium">
                        Titel
                    </label>
                    <input
                        id="title"
                        value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                        className="w-full rounded border border-zinc-300 px-3 py-2"
                    />
                    {form.errors.title && <p className="mt-1 text-sm text-red-600">{form.errors.title}</p>}
                </div>
                <LinkPicker
                    links={links}
                    selected={form.data.link_ids}
                    onChange={(ids) => form.setData('link_ids', ids)}
                    error={form.errors.link_ids}
                />
                <div className="flex gap-3">
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="rounded bg-zinc-900 px-4 py-2 text-white disabled:opacity-50"
                    >
                        Speichern
                    </button>
                    <Link href="/status-pages" className="px-4 py-2 underline">
                        Abbrechen
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
