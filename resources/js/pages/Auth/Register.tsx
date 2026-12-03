import { Form, Head, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import GuestLayout from '../../layouts/GuestLayout';

export default function Register() {
    return (
        <GuestLayout title="Konto erstellen">
            <Head title="Registrieren" />
            <Form
                action="/register"
                method="post"
                resetOnSuccess={['password', 'password_confirmation']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" name="name" autoComplete="name" error={errors.name} />
                        <Field label="E-Mail" name="email" type="email" autoComplete="email" error={errors.email} />
                        <Field
                            label="Passwort"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password}
                        />
                        <Field
                            label="Passwort wiederholen"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password_confirmation}
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded bg-zinc-900 px-4 py-2 text-white disabled:opacity-50"
                        >
                            Registrieren
                        </button>
                        <p className="text-sm text-zinc-500">
                            Schon ein Konto?{' '}
                            <Link href="/login" className="underline">
                                Anmelden
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
