import { ArrowDown, Check, Pin, PinOff, Reply, SmilePlus, Hash, Pencil, SendHorizontal, Trash2, X } from 'lucide-react';
import { router } from '@inertiajs/react';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import Avatar from './Avatar';
import { request, type Channel, type Message, type Person } from './shared';

type Props = {
    canPin: boolean;
    pins: Message[];
    channel: Channel;
    messages: Message[];
    hasMore: boolean;
    user: Person;
    canRemove: (authorId: string) => boolean;
    typing: boolean;
    whisper: () => void;
};
const dateFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
function merge(current: Message[], updates: Message[]) {
    const all = new Map(current.map((message) => [message.id, message]));
    for (const message of updates) {
        if ((all.get(message.id)?.version ?? 0) <= message.version) all.set(message.id, message);
    }
    return Array.from(all.values()).sort((a, b) => a.id.length - b.id.length || a.id.localeCompare(b.id));
}
type Pending = { replyId?: string; body: string; client_id: string; failed: boolean };

export default function Conversation({
    pins,
    canPin,
    channel,
    messages,
    hasMore,
    user,
    canRemove,
    typing,
    whisper,
}: Props) {
    const composer = useRef<HTMLTextAreaElement>(null);
    const [replyTo, setReplyTo] = useState<Message | null>(null);
    const [picker, setPicker] = useState<string | null>(null);
    const [showPins, setShowPins] = useState(false);
    const [items, setItems] = useState(messages);
    const [pending, setPending] = useState<Pending[]>([]);
    const [editing, setEditing] = useState<{ id: string; body: string } | null>(null);
    const [draft, setDraft] = useState('');
    const [more, setMore] = useState(hasMore);
    const [loading, setLoading] = useState(false);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState('');
    const [bottom, setBottom] = useState(true);
    const list = useRef<HTMLDivElement>(null);
    const scrollAnchor = useRef<number | null>(null);
    const latest = items.at(-1)?.id;
    const path = '/channels/' + channel.id;

    const lastPage = useRef(messages);
    const revision = useRef(channel.history_revision);
    const historyGeneration = useRef(0);
    const olderLoaded = useRef(false);
    const [historyChanged, setHistoryChanged] = useState(false);
    useEffect(() => {
        // A disconnected client can miss more than a page. Keep pagination contiguous.
        const previous = lastPage.current;
        lastPage.current = messages;
        const gap = hasMore && !previous.some((p) => messages.some((m) => m.id === p.id));
        const revised = revision.current !== channel.history_revision;
        revision.current = channel.history_revision;
        if (gap || (revised && hasMore)) {
            historyGeneration.current++;
            if (olderLoaded.current) setHistoryChanged(true);
            olderLoaded.current = false;
            setMore(true);
            setItems(messages);
        } else {
            setItems((current) => merge(current, messages));
        }
    }, [messages, hasMore, channel.history_revision]);

    useLayoutEffect(() => {
        const el = list.current;
        if (!el) return;
        if (scrollAnchor.current !== null) {
            el.scrollTop = el.scrollHeight - scrollAnchor.current;
            scrollAnchor.current = null;
        } else if (bottom) el.scrollTop = el.scrollHeight;
    }, [items, pending, bottom]);

    useEffect(() => {
        if (!bottom || !latest || !channel.unread) return;
        function markRead() {
            if (document.visibilityState === 'visible' && latest)
                void request(path + '/read', 'POST', { message_id: latest }).catch(() =>
                    setError('Gagal memperbarui tanda baca.'),
                );
        }
        const timer = window.setTimeout(markRead, 350);
        document.addEventListener('visibilitychange', markRead);
        return () => {
            window.clearTimeout(timer);
            document.removeEventListener('visibilitychange', markRead);
        };
    }, [latest, path, bottom, channel.unread]);

    async function older() {
        const generation = historyGeneration.current;
        setLoading(true);
        try {
            const data = await request<{ messages: Message[]; has_more: boolean }>(
                path + '/messages?before=' + items[0].id,
            );
            if (historyGeneration.current !== generation) return;
            olderLoaded.current = true;
            setHistoryChanged(false);
            if (list.current) scrollAnchor.current = list.current.scrollHeight - list.current.scrollTop;
            setItems((current) => merge(current, data.messages));
            setMore(data.has_more);
        } catch {
            setError('Pesan sebelumnya gagal dimuat.');
        } finally {
            setLoading(false);
        }
    }

    async function toggle(m: Message, emoji?: string) {
        if (saving) return;
        const remove = emoji ? m.reactions.some((r) => r.emoji === emoji && r.mine) : m.pinned;
        const action = emoji ? 'reactions/' + encodeURIComponent(emoji) : 'pin';
        setSaving(true);
        setPicker(null);
        try {
            const { message } = await request<{ message: Message }>(
                '/messages/' + m.id + '/' + action,
                remove ? 'DELETE' : 'PUT',
            );
            setItems((current) => (current.some((i) => i.id === m.id) ? merge(current, [message]) : current));
            if (!emoji || m.pinned) router.reload({ only: ['pins'] });
        } catch {
            setError(emoji ? 'Reaksi gagal disimpan.' : 'Gagal memperbarui sematan. Periksa izin atau batas 50 pesan.');
        } finally {
            setSaving(false);
        }
    }
    function reply(m: Message) {
        setReplyTo(m);
        setShowPins(false);
        composer.current?.focus();
    }
    async function send(body: string, id = crypto.randomUUID() as string, replyId?: string) {
        if (!body.trim()) return;
        setBottom(true);
        setPending((current) => [
            ...current.filter((p) => p.client_id !== id),
            { client_id: id, body, replyId, failed: false },
        ]);
        try {
            const { message } = await request<{ message: Message }>(path + '/messages', 'POST', {
                body,
                client_id: id,
                ...(replyId ? { reply_to_id: replyId } : {}),
            });
            setItems((current) => merge(current, [message]));
            setPending((current) => current.filter((p) => p.client_id !== id));
        } catch {
            setPending((current) => current.map((p) => (p.client_id === id ? { ...p, failed: true } : p)));
        }
    }
    function submit() {
        if (!draft.trim()) return;
        void send(draft.trim(), undefined, replyTo?.id);
        setReplyTo(null);
        setDraft('');
    }
    async function change(id: string, body?: string) {
        if (body === undefined && !window.confirm('Hapus pesan ini?')) return;
        setSaving(true);
        try {
            const { message } = await request<{ message: Message }>(
                '/messages/' + id,
                body === undefined ? 'DELETE' : 'PATCH',
                body === undefined ? undefined : { body },
            );
            setItems((current) => merge(current, [message]));
            setEditing(null);
        } catch {
            setError('Perubahan pesan gagal disimpan. Coba lagi.');
        } finally {
            setSaving(false);
        }
    }
    return (
        <>
            {pins.length > 0 && (
                <section className="max-h-[35%] overflow-y-auto border-b border-line bg-mint/5">
                    <button
                        className="flex w-full items-center gap-2 px-5 py-2 text-left text-xs font-bold text-mint"
                        aria-expanded={showPins}
                        onClick={() => setShowPins(!showPins)}
                    >
                        <Pin size={14} />
                        {pins.length} pesan disematkan<span className="ml-auto">{showPins ? 'Tutup' : 'Lihat'}</span>
                    </button>
                    {showPins &&
                        pins.map((m) => (
                            <div key={m.id} className="flex items-center gap-2 border-t border-line px-5 py-2 text-sm">
                                <div className="min-w-0 flex-1">
                                    <strong>{m.author.name}</strong>
                                    <p className="whitespace-pre-wrap wrap-anywhere">{m.body}</p>
                                </div>
                                <button className="icon" aria-label="Balas sematan" onClick={() => reply(m)}>
                                    <Reply size={16} />
                                </button>
                                {canPin && (
                                    <button
                                        className="icon"
                                        aria-label="Lepas sematan"
                                        disabled={saving}
                                        onClick={() => void toggle(m)}
                                    >
                                        <PinOff size={16} />
                                    </button>
                                )}
                            </div>
                        ))}
                </section>
            )}
            <div
                ref={list}
                onScroll={(event) => {
                    const el = event.currentTarget;
                    setBottom(el.scrollHeight - el.scrollTop - el.clientHeight < 40);
                }}
                className="flex min-h-0 flex-1 flex-col overflow-y-auto overscroll-contain px-4 py-4 md:px-6"
                style={{ overflowAnchor: 'none' }}
            >
                {more ? (
                    <div className="mb-4 shrink-0 text-center">
                        {historyChanged && (
                            <p role="status" className="hint mb-2 text-xs">
                                Riwayat berubah. Muat ulang pesan sebelumnya untuk melihat perubahan.
                            </p>
                        )}
                        <button disabled={loading} onClick={() => void older()} className="textlink">
                            {loading ? 'Memuat…' : 'Muat pesan sebelumnya'}
                        </button>
                    </div>
                ) : (
                    <div className="mt-auto mb-2 shrink-0 border-b border-line pt-6 pb-5 md:pb-7">
                        <span className="mb-4 inline-grid size-12 -rotate-6 place-items-center rounded-2xl rounded-bl-sm border border-mint/25 bg-mint/10 text-mint">
                            <Hash size={26} aria-hidden />
                        </span>
                        <h2 className="text-2xl font-extrabold tracking-tight text-balance wrap-anywhere md:text-3xl">
                            Selamat datang di #{channel.name}
                        </h2>
                        <p className="hint mt-2 max-w-prose wrap-anywhere">
                            {channel.topic || 'Ini awal percakapan di kanal ini. Sapa teman-temanmu!'}
                        </p>
                    </div>
                )}
                <div role="log" aria-label="Pesan" className="shrink-0">
                    {items.map((m) => {
                        const mine = m.author.id === user.id;
                        return (
                            <article
                                key={m.id}
                                className="group relative -mx-2 flex gap-3 rounded-xl px-2 py-2.5 hover:bg-white/3 focus-within:bg-white/3"
                            >
                                <Avatar person={m.author} />
                                <div className="min-w-0 flex-1">
                                    <div className="mb-1 flex flex-wrap items-baseline gap-x-2 sm:pr-48">
                                        <span
                                            title={'@' + m.author.username}
                                            className={'font-bold wrap-anywhere ' + (mine ? 'text-mint' : '')}
                                        >
                                            {m.author.name}
                                        </span>
                                        <time className="text-[11px] text-muted" dateTime={m.created_at}>
                                            {dateFormat.format(new Date(m.created_at))}
                                        </time>
                                    </div>
                                    {m.deleted_at ? (
                                        <p className="text-muted italic">Pesan dihapus</p>
                                    ) : editing?.id === m.id ? (
                                        <div className="flex items-center gap-1">
                                            <textarea
                                                aria-label="Ubah pesan"
                                                className="field"
                                                value={editing.body}
                                                maxLength={4000}
                                                onChange={(e) => setEditing({ ...editing, body: e.target.value })}
                                            />
                                            <button
                                                className="icon"
                                                aria-label="Simpan pesan"
                                                disabled={saving || !editing.body.trim()}
                                                onClick={() => void change(m.id, editing.body.trim())}
                                            >
                                                <Check size={18} />
                                            </button>
                                            <button
                                                className="icon"
                                                aria-label="Batal"
                                                onClick={() => setEditing(null)}
                                            >
                                                <X size={18} />
                                            </button>
                                        </div>
                                    ) : (
                                        <>
                                            {m.reply && (
                                                <blockquote className="mb-1 truncate rounded-r-md border-l-2 border-mint/60 bg-raised px-2 py-1 text-xs text-muted">
                                                    <strong className="mr-2">{m.reply.name}</strong>
                                                    {m.reply.deleted ? 'Pesan dihapus' : m.reply.body}
                                                </blockquote>
                                            )}
                                            <p className="leading-relaxed whitespace-pre-wrap text-slate-200 wrap-anywhere">
                                                {m.body}
                                                {m.edited_at && <small className="text-muted"> (diubah)</small>}
                                            </p>
                                            {m.pinned && (
                                                <span className="mt-1 flex items-center gap-1 text-xs text-mint">
                                                    <Pin size={12} />
                                                    Disematkan
                                                </span>
                                            )}
                                            {!!m.reactions?.length && (
                                                <div className="mt-1 flex flex-wrap gap-1">
                                                    {m.reactions.map((r) => (
                                                        <button
                                                            key={r.emoji}
                                                            disabled={saving}
                                                            aria-pressed={r.mine}
                                                            onClick={() => void toggle(m, r.emoji)}
                                                            className={
                                                                'rounded-full border px-2 py-1 text-xs ' +
                                                                (r.mine
                                                                    ? 'border-mint/50 bg-mint/10 text-mint'
                                                                    : 'border-line bg-raised')
                                                            }
                                                        >
                                                            {r.emoji} {r.count}
                                                        </button>
                                                    ))}
                                                </div>
                                            )}
                                            <div className="flex flex-wrap sm:absolute sm:top-0 sm:right-1 sm:rounded-lg sm:border sm:border-line sm:bg-panel sm:shadow-md sm:pointer-fine:opacity-0 sm:pointer-fine:group-focus-within:opacity-100 sm:pointer-fine:group-hover:opacity-100">
                                                <button
                                                    aria-label="Tambah reaksi"
                                                    className="icon"
                                                    aria-expanded={picker === m.id}
                                                    onClick={() => setPicker(picker === m.id ? null : m.id)}
                                                >
                                                    <SmilePlus size={16} />
                                                </button>
                                                <button
                                                    aria-label="Balas pesan"
                                                    className="icon"
                                                    onClick={() => reply(m)}
                                                >
                                                    <Reply size={16} />
                                                </button>
                                                {canPin && (
                                                    <button
                                                        aria-label={m.pinned ? 'Lepas sematan' : 'Sematkan pesan'}
                                                        className="icon"
                                                        disabled={saving}
                                                        onClick={() => void toggle(m)}
                                                    >
                                                        {m.pinned ? <PinOff size={15} /> : <Pin size={15} />}
                                                    </button>
                                                )}
                                                {mine && (
                                                    <button
                                                        aria-label="Ubah pesan"
                                                        className="icon"
                                                        onClick={() => setEditing(m)}
                                                    >
                                                        <Pencil size={15} />
                                                    </button>
                                                )}
                                                {(mine || canRemove(m.author.id)) && (
                                                    <button
                                                        aria-label="Hapus pesan"
                                                        disabled={saving}
                                                        className="icon hover:text-coral"
                                                        onClick={() => void change(m.id)}
                                                    >
                                                        <Trash2 size={15} />
                                                    </button>
                                                )}
                                            </div>
                                            {picker === m.id && (
                                                <div
                                                    className="mt-2 flex w-fit flex-wrap gap-1 rounded-xl border border-line bg-raised p-1"
                                                    aria-label="Pilih reaksi"
                                                    role="group"
                                                >
                                                    {['👍', '❤️', '😂', '🎉', '😮', '😢', '🔥', '👀'].map((emoji) => (
                                                        <button
                                                            key={emoji}
                                                            className="icon"
                                                            disabled={saving}
                                                            onClick={() => void toggle(m, emoji)}
                                                        >
                                                            {emoji}
                                                        </button>
                                                    ))}
                                                </div>
                                            )}
                                        </>
                                    )}
                                </div>
                            </article>
                        );
                    })}
                    {pending
                        .filter((p) => !items.some((m) => m.client_id === p.client_id && m.author.id === user.id))
                        .map((p) => (
                            <div key={p.client_id} className="flex gap-3 py-3 text-muted">
                                <Avatar person={user} />
                                <div className="min-w-0">
                                    <p className="whitespace-pre-wrap wrap-anywhere">{p.body}</p>
                                    {p.failed ? (
                                        <button
                                            className="text-coral"
                                            onClick={() => void send(p.body, p.client_id, p.replyId)}
                                        >
                                            Gagal kirim · Coba lagi
                                        </button>
                                    ) : (
                                        <small>Mengirim…</small>
                                    )}
                                </div>
                            </div>
                        ))}
                </div>
            </div>
            <div className="relative shrink-0 px-3 pt-2 pb-3 md:px-5 md:pb-4">
                {replyTo && (
                    <div className="mb-2 flex items-center gap-2 rounded-xl bg-raised px-3 py-1 text-xs">
                        <Reply size={16} className="shrink-0 text-mint" />
                        <div className="min-w-0 flex-1">
                            <strong>Balas {replyTo.author.name}</strong>
                            <p className="truncate text-muted">
                                {items.find((m) => m.id === replyTo.id)?.body || 'Pesan sebelumnya'}
                            </p>
                        </div>
                        <button aria-label="Batal membalas" className="icon" onClick={() => setReplyTo(null)}>
                            <X size={16} />
                        </button>
                    </div>
                )}
                {typing && <p className="pb-2 text-xs text-muted">Seseorang sedang mengetik…</p>}
                {!bottom && (
                    <button
                        className="secondary absolute right-6 bottom-full shadow-lg"
                        onClick={() => setBottom(true)}
                    >
                        <ArrowDown size={16} />
                        Pesan terbaru
                    </button>
                )}
                {error && (
                    <div role="alert" className="flex items-center justify-between text-coral">
                        {error}
                        <button className="icon" aria-label="Tutup" onClick={() => setError('')}>
                            <X size={16} />
                        </button>
                    </div>
                )}
                <div className="flex items-end gap-2 rounded-2xl border border-line bg-raised p-2 pl-4 shadow-sm focus-within:border-mint/65">
                    <textarea
                        ref={composer}
                        rows={1}
                        aria-label="Tulis pesan"
                        maxLength={4000}
                        className="max-h-36 min-h-10 min-w-0 flex-1 resize-none py-2 text-base outline-none placeholder:text-muted md:text-sm [field-sizing:content]"
                        placeholder={'Kirim pesan ke #' + channel.name}
                        value={draft}
                        onChange={(e) => {
                            setDraft(e.target.value);
                            if (e.target.value.trim()) whisper();
                        }}
                        onKeyDown={(e) => {
                            if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
                                e.preventDefault();
                                submit();
                            }
                        }}
                    />
                    <button
                        aria-label="Kirim pesan"
                        disabled={!draft.trim()}
                        className="primary size-10 p-0 disabled:cursor-default"
                        onClick={submit}
                    >
                        <SendHorizontal size={19} />
                    </button>
                </div>
            </div>
        </>
    );
}
