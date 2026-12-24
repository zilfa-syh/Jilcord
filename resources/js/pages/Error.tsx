import { Link } from '@inertiajs/react';
import AuthLayout from '../layouts/AuthLayout';
export default function Error({ error }: { error: { status: number; message: string } }) {
    return (
        <AuthLayout title={'Kesalahan ' + error.status} description={error.message}>
            <Link href="/" className="primary">
                Kembali ke Jilcord
            </Link>
        </AuthLayout>
    );
}
