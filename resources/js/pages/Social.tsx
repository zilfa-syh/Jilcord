import { Head, Link, router } from '@inertiajs/react';
import { ArrowLeft, Bell, Check, MessagesSquare, Plus, RefreshCcw, UsersRound, X } from 'lucide-react';
import { useEffect, useState, useRef } from 'react';
import Avatar from '../components/chat/Avatar';
import { request } from '../components/chat/shared';
import MediaDock from '../components/MediaDock';
import UserDock from '../components/UserDock';
import SidebarSearch from '../components/SidebarSearch';
import Brand from '../components/Brand';
import People, { BlockButton, type Visit } from '../components/social/People';
import PrivateChat from '../components/social/PrivateChat';
import { peer, stamp, type SocialProps } from '../components/social/types';
import { useVoice } from '../components/social/useVoice';

const titles = { group: 'Buat grup', notifications: 'Notifikasi', members: 'Anggota grup' };
const descriptions = {
    request: 'mengirim permintaan pertemanan',
    accepted: 'menerima permintaan pertemananmu',
    group: 'mengundangmu ke grup',
    message: 'mengirim pesan baru',
};

export default function Social(data: SocialProps) {
    const {
        auth: { user },
        conversation,
        conversations,
        notifications,
        friends,
    } = data;
    const [inMediaRoom, setInMediaRoom] = useState(false);
    const voice = useVoice({ user, conversation, friends, inMediaRoom });
    const [query, setQuery] = useState('');
    const search = query.trim().toLocaleLowerCase('id');
    const matchingThreads = conversations.filter((thread) => {
        const other = peer(thread, user.id);
        return [thread.name, other?.username, other && '@' + other.username].some((value) =>
            value?.toLocaleLowerCase('id').includes(search),
        );
    });
    const [panel, open] = useState<keyof typeof titles | null>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [selected, select] = useState<string[]>([]);
    const dialog = useRef<HTMLDialogElement>(null);
    const [inbox, setInbox] = useState(false);
    const close = () => {
        open(null);
        setError('');
        select([]);
    };
    useEffect(() => {
        if (!panel) return;
        const el = dialog.current;
        el?.showModal();
        return () => el?.close();
    }, [panel]);
    const visit: Visit = (url, method = 'post', values = {}) => {
        if (busy) return;
        setBusy(true);
        setError('');
        router.visit(url, {
            method,
            data: values,
            preserveState: true,
            preserveScroll: true,
            onSuccess: () => {
                close();
                setInbox(false);
            },
            onError: (errors) => setError(Object.values(errors)[0] || 'Perubahan gagal disimpan.'),
            onFinish: () => setBusy(false),
        });
    };

    async function markRead(id?: string) {
        if (busy) return;
        setBusy(true);
        setError('');
        try {
            await request(id ? `/notifications/${id}/read` : '/notifications/read', 'POST');
            const refreshFailed = () => {
                setError('Gagal memuat status notifikasi. Muat ulang halaman.');
                return false;
            };
            router.reload({
                only: ['notifications', 'unread_social'],
                onNetworkError: refreshFailed,
                onHttpException: refreshFailed,
                onFinish: () => setBusy(false),
            });
        } catch {
            setError('Gagal menandai notifikasi. Coba lagi.');
            setBusy(false);
        }
    }

    const alert = error && (
        <p role="alert" className="p-3 text-sm text-coral">
            {error}
        </p>
    );
    return (
        <main aria-busy={busy} className="flex h-dvh flex-col overflow-hidden">
            <Head title={(conversation?.name ?? 'Teman dan pesan') + ' · Jilcord'} />
            <header className="flex min-h-16 items-center gap-2 border-b border-line px-3 md:gap-5 md:px-6">
                <Link href="/app" className="hidden md:inline-flex">
                    <Brand />
                </Link>
                <Link
                    href="/app"
                    className="inline-flex items-center gap-2 rounded-xl px-3 py-2 font-bold text-muted hover:bg-raised hover:text-white"
                >
                    <ArrowLeft size={17} />
                    Komunitas
                </Link>
                <button className="icon ml-auto" aria-label="Muat ulang" onClick={() => router.reload()}>
                    <RefreshCcw size={16} />
                </button>
                <button
                    className="icon relative"
                    aria-label={'Notifikasi, ' + data.unread_social + ' belum dibaca'}
                    title="Notifikasi"
                    onClick={() => open('notifications')}
                >
                    <Bell size={19} />
                    {data.unread_social > 0 && (
                        <span className="absolute -top-1 -right-1 rounded-full bg-coral px-1.5 py-0.5 text-[10px] font-extrabold text-ink">
                            {Math.min(data.unread_social, 99)}
                        </span>
                    )}
                </button>
            </header>
            {!conversation && (
                <nav className="flex border-b border-line p-2 md:hidden">
                    <button
                        className={'menu-row justify-center ' + (!inbox ? 'bg-mint/10 text-mint' : '')}
                        aria-pressed={!inbox}
                        onClick={() => setInbox(false)}
                    >
                        Teman{data.incoming.length > 0 && ' (' + data.incoming.length + ')'}
                    </button>
                    <button
                        className={'menu-row justify-center ' + (inbox ? 'bg-mint/10 text-mint' : '')}
                        aria-pressed={inbox}
                        onClick={() => setInbox(true)}
                    >
                        Pesan{' '}
                        {conversations.some((thread) => thread.unread) && (
                            <span className="size-2 rounded-full bg-coral" aria-label="Belum dibaca" role="img" />
                        )}
                    </button>
                </nav>
            )}
            {!panel && alert}
            <div className="flex min-h-0 flex-1 flex-col md:flex-row">
                <aside className="contents md:flex md:w-64 md:shrink-0 md:flex-col md:border-r md:border-line md:bg-panel lg:w-72">
                    <div
                        className={
                            'min-h-0 flex-1 overflow-y-auto bg-panel p-3 md:block ' +
                            (!inbox || conversation ? 'hidden' : '')
                        }
                    >
                        <Link
                            href="/social"
                            aria-current={!conversation ? 'page' : undefined}
                            className={
                                'menu-row hidden py-3 font-bold md:flex ' +
                                (!conversation ? 'bg-mint/10 text-mint' : '')
                            }
                        >
                            <UsersRound size={18} />
                            Teman
                            {data.incoming.length > 0 && (
                                <span className="ml-auto rounded-full bg-coral px-2 text-xs leading-5 text-ink">
                                    {data.incoming.length}
                                </span>
                            )}
                        </Link>
                        <div className="mb-3 flex items-center justify-between gap-2 px-2 md:mt-6">
                            <h2 className="eyebrow">Percakapan</h2>
                            <button
                                className="inline-flex items-center gap-1 rounded-lg p-2 text-xs font-bold text-mint hover:bg-raised"
                                onClick={() => open('group')}
                            >
                                <Plus size={15} />
                                Buat grup
                            </button>
                        </div>
                        {conversations.length > 0 && (
                            <SidebarSearch label="Cari percakapan" value={query} change={setQuery} />
                        )}
                        {!conversations.length && (
                            <div className="px-3 py-5 text-center">
                                <MessagesSquare className="mx-auto mb-4 text-muted" />
                                <p className="font-bold">Belum ada percakapan</p>
                                <p className="hint mt-2 text-xs">Kirim pesan dari daftar teman atau buat grup baru.</p>
                            </div>
                        )}
                        {conversations.length > 0 && matchingThreads.length === 0 && (
                            <p role="status" className="px-2 py-4 text-sm text-muted">
                                Percakapan tidak ditemukan.
                            </p>
                        )}
                        {matchingThreads.map((thread) => {
                            const other = peer(thread, user.id);
                            const active = thread.id === conversation?.id;
                            return (
                                <Link
                                    key={thread.id}
                                    href={'/social/' + thread.id}
                                    aria-current={active ? 'page' : undefined}
                                    className={'menu-row mb-1 ' + (active ? 'bg-raised text-mint' : '')}
                                >
                                    {other ? (
                                        <Avatar person={other} />
                                    ) : (
                                        <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-mint/10 text-mint">
                                            <UsersRound size={18} />
                                        </span>
                                    )}
                                    <div className="min-w-0">
                                        <p className="truncate font-bold">{thread.name}</p>
                                        <p className="mt-0.5 truncate text-xs text-muted">
                                            {other ? '@' + other.username : thread.members.length + ' anggota'}
                                        </p>
                                    </div>
                                    {thread.unread && (
                                        <span
                                            role="img"
                                            aria-label="Belum dibaca"
                                            className="ml-auto size-2 shrink-0 rounded-full bg-coral"
                                        />
                                    )}
                                </Link>
                            );
                        })}
                    </div>
                    <UserDock user={user} status={voice.ready ? 'connected' : 'offline'}>
                        {voice.controls}
                        {voice.notificationSettings}
                        {data.media_enabled && conversation?.group && (
                            <MediaDock
                                key={user.id + ':' + conversation.id}
                                endpoint={'/conversations/' + conversation.id + '/media'}
                                label={conversation.name}
                                capacity={conversation.members.length}
                                disabled={voice.calling}
                                onSessionChange={setInMediaRoom}
                            />
                        )}
                        {!data.media_enabled && conversation?.group && (
                            <p className="px-2 py-1.5 text-xs text-muted">
                                Ruang suara grup belum tersedia di server ini.
                            </p>
                        )}
                    </UserDock>
                </aside>
                {conversation ? (
                    <section className="flex min-h-0 min-w-0 flex-1 flex-col">
                        <PrivateChat
                            data={data}
                            thread={conversation}
                            key={conversation.id}
                            visit={visit}
                            showMembers={() => open('members')}
                        />
                    </section>
                ) : (
                    <section className={'min-h-0 min-w-0 flex-1 overflow-y-auto md:block ' + (inbox ? 'hidden' : '')}>
                        <People data={data} visit={visit} />
                    </section>
                )}
            </div>
            {panel && (
                <dialog
                    ref={dialog}
                    aria-labelledby="social-panel"
                    onCancel={close}
                    className="m-auto max-h-[90dvh] w-[min(92vw,440px)] overflow-y-auto rounded-2xl border border-line bg-panel p-5 text-white shadow-2xl backdrop:bg-black/65"
                >
                    <div className="mb-5 flex items-center justify-between">
                        <h2 id="social-panel" className="text-xl font-extrabold">
                            {titles[panel]}
                        </h2>
                        <button className="icon" onClick={close} aria-label="Tutup">
                            <X size={18} />
                        </button>
                    </div>
                    {panel === 'group' &&
                        (friends.length < 2 ? (
                            <p className="hint">Tambahkan minimal dua teman untuk membuat grup.</p>
                        ) : (
                            <form
                                className="space-y-4"
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    const name = new FormData(e.currentTarget).get('name');
                                    visit('/conversations', 'post', {
                                        name: typeof name === 'string' ? name.trim() : '',
                                        members: selected,
                                    });
                                }}
                            >
                                <label className="block font-bold">
                                    Nama grup
                                    <input
                                        className="field mt-2"
                                        name="name"
                                        placeholder="Misalnya, Klub Film"
                                        maxLength={64}
                                        required
                                    />
                                </label>
                                <fieldset>
                                    <legend className="hint mb-3">Pilih 2–9 teman · {selected.length} dipilih</legend>
                                    <div className="max-h-[40dvh] overflow-y-auto">
                                        {friends.map((person) => (
                                            <label key={person.id} className="menu-row cursor-pointer">
                                                <Avatar person={person} />
                                                <span className="min-w-0 flex-1 truncate">
                                                    {person.name}
                                                    <span className="block truncate text-xs text-muted">
                                                        @{person.username}
                                                    </span>
                                                </span>
                                                <input
                                                    type="checkbox"
                                                    className="size-5"
                                                    checked={selected.includes(person.id)}
                                                    disabled={selected.length >= 9 && !selected.includes(person.id)}
                                                    onChange={(e) =>
                                                        select(
                                                            e.target.checked
                                                                ? [...selected, person.id]
                                                                : selected.filter((id) => id !== person.id),
                                                        )
                                                    }
                                                />
                                            </label>
                                        ))}
                                    </div>
                                </fieldset>
                                <button className="primary w-full" disabled={busy || selected.length < 2}>
                                    {busy ? 'Membuat…' : 'Buat grup'}
                                </button>
                            </form>
                        ))}
                    {panel === 'members' &&
                        conversation?.members.map((person) => (
                            <div key={person.id} className="flex items-center gap-3 py-2">
                                <Avatar person={person} />
                                <span className="min-w-0 flex-1 truncate">
                                    {person.name}
                                    <span className="block truncate text-xs text-muted">@{person.username}</span>
                                </span>
                                {person.id !== user.id && (
                                    <BlockButton
                                        user={person}
                                        visit={visit}
                                        blocked={data.blocks.some((p) => p.id === person.id)}
                                    />
                                )}
                            </div>
                        ))}
                    {panel === 'notifications' && (
                        <>
                            <p className="sr-only" role="status">
                                {busy ? 'Memperbarui notifikasi…' : data.unread_social + ' notifikasi belum dibaca'}
                            </p>
                            {!notifications.length && <p className="hint">Belum ada notifikasi.</p>}
                            {data.unread_social > 0 && (
                                <button className="textlink mb-3" disabled={busy} onClick={() => void markRead()}>
                                    Tandai semua dibaca
                                </button>
                            )}
                            {notifications.map((n) => (
                                <div key={n.id} className="flex items-center gap-1">
                                    <Link
                                        href={n.conversation_id ? '/social/' + n.conversation_id : '/social'}
                                        onClick={close}
                                        className="menu-row min-w-0 flex-1"
                                    >
                                        <Avatar person={n.actor} />
                                        <span className="min-w-0 flex-1 wrap-anywhere">
                                            <strong>{n.actor.name}</strong> {descriptions[n.kind]}
                                            <time className="mt-1 block text-xs text-muted" dateTime={n.created_at}>
                                                {stamp.format(new Date(n.created_at))}
                                            </time>
                                        </span>
                                        {!n.read && (
                                            <span
                                                role="img"
                                                aria-label="Belum dibaca"
                                                className="size-2 shrink-0 rounded-full bg-coral"
                                            />
                                        )}
                                    </Link>
                                    {!n.read && (
                                        <button
                                            className="icon hover:text-mint"
                                            title="Tandai dibaca"
                                            aria-label={`Tandai dibaca dari ${n.actor.name}, ${stamp.format(new Date(n.created_at))}`}
                                            disabled={busy}
                                            onClick={() => void markRead(n.id)}
                                        >
                                            <Check aria-hidden="true" size={18} />
                                        </button>
                                    )}
                                </div>
                            ))}
                        </>
                    )}
                    {alert}
                </dialog>
            )}
        </main>
    );
}
