import { Form, Head, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import GuestLayout from '../../layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout title="Anmelden">
            <Head title="Anmelden" />
            <Form action="/login" method="post" resetOnSuccess={['password']} className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="E-Mail" name="email" type="email" autoComplete="email" error={errors.email} />
                        <Field
                            label="Passwort"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="remember" value="true" /> Angemeldet bleiben
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded bg-zinc-900 px-4 py-2 text-white disabled:opacity-50"
                        >
                            Anmelden
                        </button>
                        <p className="text-sm text-zinc-500">
                            Noch kein Konto?{' '}
                            <Link href="/register" className="underline">
                                Registrieren
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
