import { useForm } from '@inertiajs/react';
import { AtSign, Ban, Check, MessageCircle, Send, UserMinus, UsersRound, X } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import Avatar from '../chat/Avatar';
import type { Person } from '../chat/shared';
import type { SocialProps } from './types';

export type Visit = (
    path: string,
    method?: 'post' | 'delete' | 'patch',
    data?: Record<string, string | string[]>,
) => void;

export function BlockButton({ user, visit, blocked = false }: { user: Person; visit: Visit; blocked?: boolean }) {
    const label = (blocked ? 'Buka blokir' : 'Blokir') + ' @' + user.username;
    return (
        <button
            type="button"
            className={blocked ? 'secondary text-xs' : 'icon hover:text-coral'}
            title={label}
            aria-label={label}
            onClick={() => {
                if (
                    blocked ||
                    window.confirm(label + '? Pertemanan akan berakhir dan pesan pribadi baru akan dihentikan.')
                )
                    visit('/blocks/' + user.id, blocked ? 'delete' : 'post');
            }}
        >
            {blocked ? 'Buka blokir' : <Ban size={16} />}
        </button>
    );
}

function Row({ user, children }: { user: Person; children: ReactNode }) {
    return (
        <li className="flex flex-wrap items-center gap-2 border-b border-line/70 py-3 last:border-0 sm:gap-3">
            <Avatar person={user} />
            <div className="min-w-20 flex-1">
                <p className="truncate font-bold">{user.name}</p>
                <p className="truncate text-xs text-muted">@{user.username}</p>
            </div>
            <div className="ml-auto flex items-center gap-1">{children}</div>
        </li>
    );
}

function AddFriend() {
    const form = useForm({ username: '' });
    const [sent, setSent] = useState(false);
    return (
        <section className="relative isolate overflow-hidden rounded-3xl border border-mint/15 bg-linear-to-r from-[#183535] to-[#192834] p-5 sm:p-7">
            <svg
                className="pointer-events-none absolute top-0 right-0 -z-10 hidden h-44 xl:block"
                viewBox="0 0 240 180"
                fill="none"
                aria-hidden
            >
                <circle cx="167" cy="78" r="76" fill="#51e5bd" opacity=".06" />
                <circle cx="167" cy="78" r="55" fill="#51e5bd" opacity=".08" />
                <path
                    d="M4 159Q80 144 85 102C92 47 34 91 78 110Q108 121 147 87"
                    stroke="#97ece2"
                    strokeDasharray="5 5"
                    strokeWidth="1.5"
                />
                <path d="M120 65L209 31L182 119L155 82Z" fill="#fcf6e2" />
                <path d="M155 82L209 31L161 93L145 103Z" fill="#ff907e" />
                <path d="M145 103L146 76L209 31L155 82Z" fill="#ffcb96" />
                <path
                    d="M107 19L110 29L120 32L110 35L107 45L104 35L94 32L104 29ZM196 116L199 126L209 129L199 132L196 142L193 132L183 129L193 126Z"
                    fill="#51e5bd"
                />
            </svg>
            <h1 className="text-2xl font-extrabold tracking-tight">Tambah teman</h1>
            <p className="mt-1 text-sm text-[#c0d7d6]">Masukkan nama pengguna temanmu di Jilcord.</p>
            <form
                className="mt-5 flex max-w-lg flex-col gap-2 sm:flex-row xl:mr-48"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.transform((data) => ({ username: data.username.trim().replace(/^@/, '') }));
                    form.post('/friends', {
                        preserveScroll: true,
                        onSuccess: () => {
                            form.reset();
                            setSent(true);
                        },
                    });
                }}
            >
                <div className="relative min-w-0 flex-1">
                    <AtSign className="absolute top-1/2 left-3 -translate-y-1/2 text-muted" size={17} />
                    <input
                        name="username"
                        aria-label="Nama pengguna"
                        placeholder="nama_pengguna"
                        autoComplete="off"
                        required
                        maxLength={33}
                        className="field pl-10"
                        value={form.data.username}
                        onChange={(e) => {
                            form.setData('username', e.target.value);
                            form.clearErrors();
                            setSent(false);
                        }}
                    />
                </div>
                <button className="primary shrink-0" disabled={form.processing}>
                    <Send size={16} />
                    {form.processing ? 'Mengirim…' : 'Kirim permintaan'}
                </button>
            </form>
            {form.hasErrors && (
                <p role="alert" className="mt-3 text-coral">
                    {Object.values(form.errors)[0]}
                </p>
            )}
            {sent && (
                <p role="status" className="mt-3 text-mint">
                    Permintaan pertemanan terkirim.
                </p>
            )}
        </section>
    );
}

export default function People({ data, visit }: { data: SocialProps; visit: Visit }) {
    const { friends, blocks, incoming, outgoing } = data;
    return (
        <div className="mx-auto w-full max-w-4xl space-y-7 p-4 pb-12 sm:p-8">
            <AddFriend />
            {incoming.length > 0 && (
                <section>
                    <h2 className="eyebrow text-mint">Permintaan masuk · {incoming.length}</h2>
                    <ul>
                        {incoming.map((user) => (
                            <Row key={user.id} user={user}>
                                <button
                                    className="primary px-3 py-2 text-xs"
                                    onClick={() => visit('/friends/' + user.id, 'patch')}
                                >
                                    <Check size={15} />
                                    Terima
                                </button>
                                <button
                                    className="icon"
                                    title="Tolak"
                                    aria-label={'Tolak @' + user.username}
                                    onClick={() => visit('/friends/' + user.id, 'delete')}
                                >
                                    <X size={18} />
                                </button>
                                <BlockButton user={user} visit={visit} />
                            </Row>
                        ))}
                    </ul>
                </section>
            )}
            <section>
                <h2 className="eyebrow">Semua teman · {friends.length}</h2>
                {friends.length === 0 && (
                    <div className="mt-3 flex items-center gap-4 rounded-2xl border border-dashed border-line p-5">
                        <UsersRound className="shrink-0 text-muted" size={26} />
                        <div>
                            <p className="font-bold">Belum ada teman</p>
                            <p className="hint mt-1 text-xs">
                                Setelah permintaan diterima, kamu bisa mengobrol dan membuat grup.
                            </p>
                        </div>
                    </div>
                )}
                <ul>
                    {friends.map((user) => (
                        <Row key={user.id} user={user}>
                            <button
                                className="icon text-mint"
                                aria-label={'Kirim pesan ke @' + user.username}
                                title="Kirim pesan"
                                onClick={() => visit('/conversations', 'post', { members: [user.id] })}
                            >
                                <MessageCircle size={19} />
                            </button>
                            <button
                                className="icon"
                                aria-label={'Hapus teman @' + user.username}
                                title="Hapus teman"
                                onClick={() => {
                                    if (window.confirm('Hapus @' + user.username + ' dari daftar teman?'))
                                        visit('/friends/' + user.id, 'delete');
                                }}
                            >
                                <UserMinus size={17} />
                            </button>
                            <BlockButton user={user} visit={visit} />
                        </Row>
                    ))}
                </ul>
            </section>
            {outgoing.length > 0 && (
                <section>
                    <h2 className="eyebrow">Permintaan terkirim · {outgoing.length}</h2>
                    <ul>
                        {outgoing.map((user) => (
                            <Row user={user} key={user.id}>
                                <button
                                    className="secondary px-3 py-2 text-xs"
                                    onClick={() => visit('/friends/' + user.id, 'delete')}
                                >
                                    Batalkan
                                </button>
                            </Row>
                        ))}
                    </ul>
                </section>
            )}
            {blocks.length > 0 && (
                <section>
                    <h2 className="eyebrow">Diblokir · {blocks.length}</h2>
                    <ul>
                        {blocks.map((user) => (
                            <Row user={user} key={user.id}>
                                <BlockButton user={user} blocked visit={visit} />
                            </Row>
                        ))}
                    </ul>
                </section>
            )}
        </div>
    );
}
