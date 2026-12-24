import { Link, router } from '@inertiajs/react';
import { ArrowLeft, SendHorizontal, UsersRound, ArrowDown, Phone } from 'lucide-react';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { request } from '../chat/shared';
import Avatar from '../chat/Avatar';
import { BlockButton, type Visit } from './People';
import { peer, stamp, type Letter, type SocialProps, type Thread } from './types';

function merge(left: Letter[], right: Letter[]) {
    return Array.from(new Map([...left, ...right].map((m) => [m.id, m])).values()).sort(
        (a, b) => a.id.length - b.id.length || a.id.localeCompare(b.id),
    );
}

export default function PrivateChat({
    data,
    thread,
    visit,
    showMembers,
    startCall,
    calling,
}: {
    data: SocialProps;
    thread: Thread;
    visit: Visit;
    showMembers: () => void;
    startCall: () => void;
    calling: boolean;
}) {
    const self = data.auth.user.id;
    const person = peer(thread, self);
    const path = '/conversations/' + thread.id;
    const [items, setItems] = useState(data.messages);
    const [more, setMore] = useState(data.has_more);
    const [busy, setBusy] = useState(false);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');
    const [draft, setDraft] = useState('');
    const [bottom, setBottom] = useState(true);
    const list = useRef<HTMLDivElement>(null);
    const retry = useRef<{ body: string; client_id: string } | null>(null);
    const previous = useRef(data.messages);
    const anchor = useRef<number | null>(null);
    const last = items.at(-1)?.id;

    useEffect(() => {
        const gap = data.has_more && !data.messages.some((m) => previous.current.some((p) => p.id === m.id));
        previous.current = data.messages;
        if (gap) {
            setItems(data.messages);
            setMore(true);
        } else setItems((current) => merge(current, data.messages));
    }, [data.messages, data.has_more]);

    useLayoutEffect(() => {
        const el = list.current;
        if (!el) return;
        if (anchor.current !== null) {
            el.scrollTop = el.scrollHeight - anchor.current;
            anchor.current = null;
        } else if (bottom) el.scrollTop = el.scrollHeight;
    }, [items, bottom]);

    useEffect(() => {
        if (!last || !bottom || !thread.unread) return;
        function read() {
            if (document.visibilityState !== 'visible' || !last) return;
            void request(path + '/read', 'POST', { message_id: last })
                .then(() =>
                    router.reload({ only: ['unread_social', 'conversations', 'conversation', 'notifications'] }),
                )
                .catch(() => setError('Gagal memperbarui tanda baca.'));
        }
        const timer = window.setTimeout(read, 400);
        document.addEventListener('visibilitychange', read);
        return () => {
            window.clearTimeout(timer);
            document.removeEventListener('visibilitychange', read);
        };
    }, [bottom, last, thread.unread, path]);

    async function load() {
        setBusy(true);
        setError('');
        try {
            const result = await request<{ messages: Letter[]; has_more: boolean }>(
                path + '/messages?before=' + items[0].id,
            );
            if (list.current) anchor.current = list.current.scrollHeight - list.current.scrollTop;
            setItems((current) => merge(current, result.messages));
            setMore(result.has_more);
        } catch {
            setError('Gagal memuat pesan sebelumnya. Coba lagi.');
        } finally {
            setBusy(false);
        }
    }

    async function send() {
        const body = draft.trim();
        if (!body || !thread.can_send || sending) return;
        setSending(true);
        setError('');
        try {
            if (retry.current?.body !== body) retry.current = { body, client_id: crypto.randomUUID() };
            const { message } = await request<{ message: Letter }>(path + '/messages', 'POST', retry.current);
            setItems((current) => merge(current, [message]));
            setDraft((current) => (current === draft ? '' : current));
            retry.current = null;
            setBottom(true);
        } catch {
            setError('Pesan belum terkirim. Periksa koneksi dan izin percakapan, lalu coba lagi.');
        } finally {
            setSending(false);
        }
    }
    return (
        <>
            <div className="flex min-h-16 items-center gap-3 border-b border-line px-3 md:px-6">
                <Link href="/social" className="icon md:hidden" aria-label="Kembali ke teman">
                    <ArrowLeft size={18} />
                </Link>
                {person ? <Avatar person={person} /> : <UsersRound className="shrink-0 text-mint" size={22} />}
                <div className="min-w-0 flex-1">
                    <h1 className="truncate text-base font-extrabold">{thread.name}</h1>
                    <p className="truncate text-xs text-muted">
                        {person ? '@' + person.username : thread.members.length + ' anggota'}
                    </p>
                </div>
                {person && thread.can_send && (
                    <button
                        className="icon hover:text-mint"
                        title="Mulai panggilan suara. Lawan bicara dapat melihat alamat IP-mu saat terhubung."
                        aria-label="Mulai panggilan suara"
                        disabled={calling}
                        onClick={startCall}
                    >
                        <Phone size={17} />
                    </button>
                )}
                {person ? (
                    <BlockButton user={person} blocked={data.blocks.some((p) => p.id === person.id)} visit={visit} />
                ) : (
                    <button onClick={showMembers} className="icon" aria-label="Anggota grup">
                        <UsersRound size={19} />
                    </button>
                )}
            </div>
            <div
                className="min-h-0 flex-1 overflow-y-auto px-4 py-6 md:px-8"
                ref={list}
                role="log"
                aria-label="Riwayat pesan"
                onScroll={(e) => {
                    const el = e.currentTarget;
                    setBottom(el.scrollHeight - el.scrollTop - el.clientHeight < 36);
                }}
            >
                {more && (
                    <div className="mb-5 text-center">
                        <button className="textlink text-xs" disabled={busy} onClick={() => void load()}>
                            {busy ? 'Memuat…' : 'Muat pesan sebelumnya'}
                        </button>
                    </div>
                )}
                {items.length === 0 && (
                    <div className="grid h-full place-content-center justify-items-center gap-3 text-center">
                        <span className="grid size-16 place-items-center rounded-3xl bg-mint/10 text-mint">
                            <SendHorizontal size={29} />
                        </span>
                        <h2 className="text-lg font-extrabold">Belum ada pesan</h2>
                        {thread.can_send && <p className="hint">Mulai percakapan dengan sapaan pertama.</p>}
                    </div>
                )}
                {items.map((m) => {
                    const mine = m.author.id === self;
                    return (
                        <article key={m.id} className={'mb-4 flex items-end gap-2 ' + (mine ? 'justify-end' : '')}>
                            {!mine && <Avatar person={m.author} />}
                            <div className="max-w-[78%] sm:max-w-[66%]">
                                <div
                                    className={
                                        'mb-1 flex flex-wrap items-baseline gap-2 text-[11px] text-muted ' +
                                        (mine ? 'justify-end' : '')
                                    }
                                >
                                    {!mine && thread.group && (
                                        <span className="font-bold wrap-anywhere text-mint">{m.author.name}</span>
                                    )}
                                    <time dateTime={m.created_at}>{stamp.format(new Date(m.created_at))}</time>
                                </div>
                                <p
                                    className={
                                        'rounded-2xl px-4 py-3 leading-relaxed wrap-anywhere whitespace-pre-wrap ' +
                                        (mine ? 'rounded-br-sm bg-[#1d483f] text-[#effff8]' : 'rounded-bl-sm bg-raised')
                                    }
                                >
                                    {m.body}
                                </p>
                            </div>
                        </article>
                    );
                })}
            </div>
            {!bottom && (
                <button
                    className="icon mx-auto -mt-12 mb-3 rounded-full bg-raised"
                    onClick={() => setBottom(true)}
                    aria-label="Pesan terbaru"
                >
                    <ArrowDown size={17} />
                </button>
            )}
            <div className="px-3 pb-4 md:px-7">
                {error && (
                    <p role="alert" className="mb-2 text-coral">
                        {error}
                    </p>
                )}
                {thread.can_send ? (
                    <form
                        className="flex items-end gap-2 rounded-2xl border border-line bg-panel p-2 focus-within:border-mint"
                        onSubmit={(e) => {
                            e.preventDefault();
                            void send();
                        }}
                    >
                        <textarea
                            value={draft}
                            onChange={(e) => setDraft(e.target.value)}
                            rows={1}
                            maxLength={4000}
                            className="max-h-36 min-h-11 min-w-0 flex-1 resize-none px-2 py-3 text-base outline-none [field-sizing:content] md:text-sm"
                            placeholder="Tulis pesan…"
                            aria-label="Tulis pesan pribadi"
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
                                    e.preventDefault();
                                    void send();
                                }
                            }}
                        />
                        <button
                            className="primary size-11 px-0"
                            disabled={sending || !draft.trim()}
                            aria-label="Kirim pesan"
                        >
                            <SendHorizontal size={20} className={sending ? 'animate-pulse' : ''} />
                        </button>
                    </form>
                ) : (
                    <p className="hint rounded-xl bg-panel p-4 text-center">
                        Kamu tidak dapat mengirim pesan baru di percakapan ini.
                    </p>
                )}
            </div>
        </>
    );
}
