import { Form, Link } from '@inertiajs/react';
import { Mail } from 'lucide-react';
import { Field, Submit } from '../../components/Fields';
import AuthLayout from '../../layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout
            title="Lupa kata sandi?"
            description="Masukkan email akunmu untuk menerima tautan pengaturan ulang."
            footer={
                <Link className="textlink" href="/login">
                    Kembali ke halaman masuk
                </Link>
            }
        >
            <Form method="post" action="/forgot-password" className="grid gap-5">
                <Field
                    name="email"
                    label="Email"
                    type="email"
                    autoComplete="email"
                    placeholder="nama@contoh.com"
                    icon={Mail}
                />
                <Submit label="Kirim tautan" />
            </Form>
        </AuthLayout>
    );
}
