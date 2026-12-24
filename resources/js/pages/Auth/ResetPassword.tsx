import { Form, Link } from '@inertiajs/react';
import { Field, NewPassword, Submit } from '../../components/Fields';
import AuthLayout from '../../layouts/AuthLayout';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return (
        <AuthLayout
            title="Atur ulang kata sandi"
            description="Buat kata sandi baru untuk akun Jilcord kamu."
            footer={
                <Link href="/forgot-password" className="textlink">
                    Minta tautan baru
                </Link>
            }
        >
            <Form method="post" action="/reset-password" className="grid gap-5">
                {({ errors }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        {errors.token && (
                            <p role="alert" className="text-coral">
                                {errors.token}
                            </p>
                        )}
                        <Field name="email" label="Email" type="email" autoComplete="email" defaultValue={email} />
                        <NewPassword />
                        <Submit label="Simpan kata sandi" />
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
