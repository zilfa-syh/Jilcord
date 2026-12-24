import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Brand from '../components/Brand';
import NightLake from '../components/NightLake';

type Props = { title: string; description: string; children: ReactNode; footer?: ReactNode };

export default function AuthLayout({ title, description, children, footer }: Props) {
    const { status } = usePage().props;
    return (
        <main className="grid min-h-dvh grid-cols-1 lg:grid-cols-2">
            <Head title={title + ' · Jilcord'} />
            <section className="flex flex-col px-6 py-8 sm:px-14 sm:py-11">
                <Link href="/" className="w-fit">
                    <Brand />
                </Link>
                <div className="mx-auto my-auto w-full max-w-[400px] py-10">
                    <h1 className="text-[clamp(1.8rem,2.65vw,2.18rem)] leading-tight font-extrabold tracking-[-0.045em]">
                        {title}
                    </h1>
                    <p className="hint mt-2.5 mb-8 text-[15px]">{description}</p>
                    {typeof status === 'string' && status && (
                        <p role="status" className="mb-4 rounded-xl bg-mint/10 p-4 text-mint">
                            {status}
                        </p>
                    )}
                    {children}
                    {footer && <div className="mt-7 text-center text-muted">{footer}</div>}
                </div>
            </section>
            <aside className="sticky top-0 hidden h-dvh py-5 pr-5 lg:block">
                <div className="relative h-full overflow-hidden rounded-[28px]">
                    <NightLake />
                    <div className="absolute inset-x-0 bottom-[7%] text-center">
                        <h2 className="text-[clamp(1.5rem,2.65vw,2.9rem)] leading-[1.18] font-extrabold tracking-[-0.045em]">
                            Satu tempat untuk
                            <br />
                            <span className="text-mint">semua ceritamu.</span>
                        </h2>
                    </div>
                </div>
            </aside>
        </main>
    );
}
