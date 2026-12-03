import { Form, Head, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import IntervalSelect from '../../components/IntervalSelect';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    link: { id: number; name: string; url: string; interval_seconds: number };
    intervals: number[];
}

export default function Edit({ link, intervals }: Props) {
    return (
        <AppLayout>
            <Head title={`${link.name} bearbeiten`} />

            <Link href={`/links/${link.id}`} className="text-sm underline">
                ← Zurück
            </Link>
            <h1 className="mt-3 mb-6 text-2xl font-semibold">Link bearbeiten</h1>

            <Form action={`/links/${link.id}`} method="put" className="flex max-w-lg flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" name="name" defaultValue={link.name} error={errors.name} />
                        <Field label="URL" name="url" defaultValue={link.url} error={errors.url} />
                        <IntervalSelect
                            defaultValue={link.interval_seconds}
                            options={intervals}
                            error={errors.interval}
                        />
                        <p className="text-sm text-zinc-500">
                            Nach dem Speichern läuft sofort eine neue Prüfung. Die bisherigen Messwerte bleiben
                            erhalten.
                        </p>
                        <div className="flex gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded bg-zinc-900 px-4 py-2 text-white disabled:opacity-50"
                            >
                                Speichern
                            </button>
                            <Link href={`/links/${link.id}`} className="px-4 py-2 underline">
                                Abbrechen
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
