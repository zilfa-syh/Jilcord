import { Form, Link } from '@inertiajs/react';
import { AtSign, Mail, UserRound } from 'lucide-react';
import { Field, NewPassword, Submit } from '../../components/Fields';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout
            title="Buat akun Jilcord"
            description="Temukan teman dan mulai komunitasmu."
            footer={
                <>
                    Sudah punya akun?{' '}
                    <Link href="/login" className="textlink">
                        Masuk
                    </Link>
                </>
            }
        >
            <Form action="/register" method="post" className="grid gap-4">
                <Field
                    name="name"
                    label="Nama tampilan"
                    autoComplete="name"
                    maxLength={64}
                    placeholder="Nama kamu"
                    icon={UserRound}
                />
                <Field
                    name="username"
                    label="Nama pengguna"
                    autoComplete="username"
                    minLength={3}
                    maxLength={32}
                    placeholder="Huruf, angka, atau garis bawah"
                    icon={AtSign}
                />
                <Field
                    name="email"
                    type="email"
                    label="Email"
                    autoComplete="email"
                    placeholder="nama@contoh.com"
                    icon={Mail}
                />
                <NewPassword />
                <Submit label="Daftar" />
            </Form>
        </AuthLayout>
    );
}
