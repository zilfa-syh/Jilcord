import { Form, Link } from '@inertiajs/react';
import { Submit } from '../../components/Fields';
import AuthLayout from '../../layouts/AuthLayout';

export default function VerifyEmail() {
    return (
        <AuthLayout
            title="Verifikasi email"
            description="Buka tautan verifikasi di kotak masuk emailmu. Jika belum ada, periksa folder spam atau kirim ulang tautannya."
            footer={
                <Link href="/app" className="textlink">
                    Kembali ke Jilcord
                </Link>
            }
        >
            <Form method="post" action="/verify-email">
                {({ errors }) => (
                    <>
                        {Object.values(errors).map((error) => (
                            <p role="alert" key={error} className="mb-4 text-coral">
                                {error}
                            </p>
                        ))}
                        <Submit label="Kirim ulang verifikasi" />
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
