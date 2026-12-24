import { Link } from '@inertiajs/react';
import { Settings2 } from 'lucide-react';
import type { ReactNode } from 'react';
import Avatar from './chat/Avatar';
import type { Person } from './chat/shared';

export default function UserDock({
    user,
    status,
    children,
    hideMobileProfile = false,
}: {
    user: Person;
    status: 'connected' | 'connecting' | 'offline';
    children: ReactNode;
    hideMobileProfile?: boolean;
}) {
    const connection =
        status === 'connected' ? 'Terhubung' : status === 'connecting' ? 'Menghubungkan…' : 'Pembaruan manual';
    return (
        <footer
            aria-label="Kontrol akun dan suara"
            className="order-last shrink-0 border-t border-line bg-ink px-2.5 pb-[max(0.5rem,env(safe-area-inset-bottom))] pt-2"
        >
            {children && <div className="max-h-[34dvh] space-y-2 overflow-y-auto md:max-h-[44dvh]">{children}</div>}
            <Link
                href="/profile"
                aria-label="Profil saya"
                className={
                    'mt-1 min-w-0 items-center gap-2 rounded-xl border border-transparent px-2 py-1.5 hover:border-line hover:bg-raised ' +
                    (hideMobileProfile ? 'hidden md:flex' : 'flex')
                }
            >
                <span className="relative shrink-0">
                    <Avatar person={user} />
                    <span
                        role="img"
                        title={connection}
                        aria-label={connection}
                        className={
                            'absolute -right-0.5 -bottom-0.5 size-3 rounded-full border-2 border-ink ' +
                            (status === 'connected' ? 'bg-mint' : status === 'connecting' ? 'bg-amber-300' : 'bg-coral')
                        }
                    />
                </span>
                <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-bold">{user.name}</span>
                    <span className="block truncate text-xs text-muted">@{user.username}</span>
                </span>
                <Settings2 className="mr-1 shrink-0 text-muted" size={17} />
            </Link>
        </footer>
    );
}
