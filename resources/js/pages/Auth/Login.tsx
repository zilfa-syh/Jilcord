import { Form, Link } from '@inertiajs/react';
import { LockKeyhole, Mail } from 'lucide-react';
import { Field, Submit } from '../../components/Fields';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout
            title="Selamat datang kembali"
            description="Masuk untuk melanjutkan obrolan di Jilcord."
            footer={
                <>
                    Belum punya akun?{' '}
                    <Link href="/register" className="textlink">
                        Daftar sekarang
                    </Link>
                </>
            }
        >
            <Form
                action="/login"
                method="post"
                className="grid gap-5"
                transform={(data) => ({ ...data, remember: !!data.remember })}
            >
                <Field
                    name="email"
                    type="email"
                    label="Email"
                    autoComplete="email"
                    placeholder="nama@contoh.com"
                    icon={Mail}
                />
                <Field
                    name="password"
                    label="Kata sandi"
                    type="password"
                    autoComplete="current-password"
                    placeholder="Masukkan kata sandi"
                    icon={LockKeyhole}
                />
                <div className="mb-1 flex flex-wrap items-center justify-between gap-2 text-[13px]">
                    <label className="flex cursor-pointer items-center gap-2">
                        <input type="checkbox" className="size-4" name="remember" value="1" />
                        Ingat saya
                    </label>
                    <Link className="textlink" href="/forgot-password">
                        Lupa kata sandi?
                    </Link>
                </div>
                <Submit label="Masuk" />
            </Form>
        </AuthLayout>
    );
}
