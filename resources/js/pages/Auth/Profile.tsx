import { Form, Link } from '@inertiajs/react';
import { Field, Submit } from '../../components/Fields';
import AuthLayout from '../../layouts/AuthLayout';

type Props = { auth: { user: { name: string; username: string } }; email: string; bio: string; verified: boolean };

export default function Profile({ auth, email, bio, verified }: Props) {
    return (
        <AuthLayout
            title="Profil saya"
            description={email}
            footer={
                <Link href="/app" className="textlink">
                    Kembali ke Jilcord
                </Link>
            }
        >
            {!verified && (
                <Link href="/verify-email" className="textlink mb-4 block">
                    Verifikasi email
                </Link>
            )}
            <Form method="post" action="/profile" className="grid gap-4">
                {({ errors }) => (
                    <>
                        <Field name="name" label="Nama tampilan" defaultValue={auth.user.name} maxLength={64} />
                        <Field
                            name="username"
                            label="Nama pengguna"
                            defaultValue={auth.user.username}
                            minLength={3}
                            maxLength={32}
                        />
                        <label>
                            Bio
                            <textarea className="field mt-2 resize-y" name="bio" defaultValue={bio} maxLength={300} />
                        </label>
                        {errors.bio && (
                            <p role="alert" className="text-coral">
                                {errors.bio}
                            </p>
                        )}
                        <Submit label="Simpan perubahan" />
                    </>
                )}
            </Form>
            <details className="mt-6 border-t border-line pt-5">
                <summary>Keluar dari perangkat lain</summary>
                <Form action="/logout-others" method="post" className="mt-4 grid gap-4" resetOnSuccess>
                    <Field name="password" type="password" label="Kata sandi" autoComplete="current-password" />
                    <Submit label="Keluar dari perangkat lain" />
                </Form>
            </details>
            <Link as="button" href="/logout" method="post" className="mt-5 text-coral">
                Keluar dari akun
            </Link>
        </AuthLayout>
    );
}
