import { Head, Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import LinkPicker from '../../components/LinkPicker';
import AppLayout from '../../layouts/AppLayout';

interface Page {
    id: number;
    title: string;
    token: string;
    link_ids: number[];
}

interface Props {
    pages: Page[];
    links: { id: number; name: string; url: string }[];
}

const shareUrl = (token: string) => `${typeof window === 'undefined' ? '' : window.location.origin}/status/${token}`;

function CopyButton({ text }: { text: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <button
            type="button"
            className="underline"
            onClick={() => {
                void navigator.clipboard.writeText(text).then(() => {
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1500);
                });
            }}
        >
            {copied ? 'Kopiert' : 'Kopieren'}
        </button>
    );
}

export default function Index({ pages, links }: Props) {
    const form = useForm<{ title: string; link_ids: number[] }>({ title: '', link_ids: [] });

    return (
        <AppLayout>
            <Head title="Status-Seiten" />

            <h1 className="mb-1 text-2xl font-semibold">Status-Seiten</h1>
            <p className="mb-6 text-sm text-zinc-500">
                Eine öffentliche Seite mit mehreren Links unter einer Adresse. Wer die Adresse kennt, sieht Name,
                Status, Uptime und Antwortzeit. URLs und Fehlertexte bleiben privat.
            </p>

            <form
                className="mb-10 flex max-w-lg flex-col gap-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.post('/status-pages', { onSuccess: () => form.reset() });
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
                        placeholder="Unsere Dienste"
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
                <button
                    type="submit"
                    disabled={form.processing}
                    className="self-start rounded bg-zinc-900 px-4 py-2 text-white disabled:opacity-50"
                >
                    Status-Seite erstellen
                </button>
            </form>

            {pages.length === 0 ? (
                <p className="text-zinc-500">Noch keine Status-Seite.</p>
            ) : (
                <ul className="flex flex-col gap-3">
                    {pages.map((page) => (
                        <li key={page.id} className="rounded-lg border border-zinc-200 bg-white p-4">
                            <div className="flex flex-wrap items-baseline justify-between gap-2">
                                <h2 className="font-medium">{page.title}</h2>
                                <span className="text-sm text-zinc-500">{page.link_ids.length} Links</span>
                            </div>
                            <a
                                href={shareUrl(page.token)}
                                target="_blank"
                                rel="noreferrer"
                                className="mt-1 block text-sm break-all underline"
                            >
                                {shareUrl(page.token)}
                            </a>
                            <div className="mt-3 flex flex-wrap gap-4 text-sm">
                                <CopyButton text={shareUrl(page.token)} />
                                <Link href={`/status-pages/${page.id}/edit`} className="underline">
                                    Bearbeiten
                                </Link>
                                <button
                                    type="button"
                                    className="underline"
                                    onClick={() => {
                                        if (
                                            window.confirm(
                                                'Neue Adresse erzeugen? Die alte funktioniert dann nicht mehr.',
                                            )
                                        ) {
                                            router.post(`/status-pages/${page.id}/token`);
                                        }
                                    }}
                                >
                                    Neue Adresse
                                </button>
                                <button
                                    type="button"
                                    className="text-red-600 underline"
                                    onClick={() => {
                                        if (
                                            window.confirm(
                                                'Diese Status-Seite löschen? Die Adresse hört auf zu funktionieren.',
                                            )
                                        ) {
                                            router.delete(`/status-pages/${page.id}`);
                                        }
                                    }}
                                >
                                    Löschen
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
