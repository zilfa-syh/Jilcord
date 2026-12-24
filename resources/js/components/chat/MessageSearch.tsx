import { useEffect, useRef, useState } from 'react';
import { request, RequestError, type Channel } from './shared';

type Match = { id: string; body: string; author: { name: string }; created_at: string };
type SearchState =
    | { status: 'idle' | 'loading' }
    | { status: 'error'; message: string }
    | { status: 'done'; messages: Match[] };

const dateFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

export default function MessageSearch({ channel }: { channel: Channel }) {
    const [query, setQuery] = useState('');
    const [state, setState] = useState<SearchState>({ status: 'idle' });
    const pending = useRef<AbortController | null>(null);
    useEffect(() => () => pending.current?.abort(), []);

    async function search() {
        const term = query.trim();
        const length = Array.from(term).length;
        pending.current?.abort();
        if (length < 2 || length > 120) {
            setState({ status: 'error', message: 'Gunakan 2–120 karakter untuk mencari pesan.' });
            return;
        }
        const controller = new AbortController();
        pending.current = controller;
        setState({ status: 'loading' });
        try {
            const params = new URLSearchParams({ q: term });
            const result = await request<{ messages: Match[] }>(
                '/channels/' + channel.id + '/messages/search?' + params,
                'GET',
                undefined,
                controller.signal,
            );
            if (!controller.signal.aborted) setState({ status: 'done', messages: result.messages });
        } catch (error) {
            if (controller.signal.aborted) return;
            setState({
                status: 'error',
                message: error instanceof RequestError ? error.message : 'Gagal mencari pesan. Silakan coba lagi.',
            });
        }
    }

    return (
        <>
            <form
                role="search"
                onSubmit={(event) => {
                    event.preventDefault();
                    void search();
                }}
            >
                <label className="mb-2 block text-sm text-muted wrap-anywhere" htmlFor="channel-search-keyword">
                    Cari di #{channel.name}
                </label>
                <div className="flex gap-2">
                    <input
                        id="channel-search-keyword"
                        type="search"
                        name="q"
                        aria-label="Kata kunci"
                        placeholder="Kata kunci…"
                        autoComplete="off"
                        className="field min-w-0 flex-1"
                        value={query}
                        onChange={(event) => {
                            pending.current?.abort();
                            setQuery(event.currentTarget.value);
                            setState({ status: 'idle' });
                        }}
                    />
                    <button type="submit" className="primary" disabled={state.status === 'loading'}>
                        Cari
                    </button>
                </div>
            </form>
            <div role="status" className="mt-3 text-sm text-muted empty:hidden">
                {state.status === 'loading' && 'Mencari pesan…'}
                {state.status === 'error' && state.message}
                {state.status === 'done' &&
                    (state.messages.length === 0
                        ? 'Tidak ada pesan yang cocok. Coba kata kunci lain.'
                        : state.messages.length +
                          ' pesan ditemukan' +
                          (state.messages.length === 30 ? ' · 30 terbaru' : ''))}
            </div>
            {state.status === 'done' && state.messages.length > 0 && (
                <ul
                    aria-label="Hasil pencarian pesan"
                    className="mt-3 max-h-[48dvh] divide-y divide-line overflow-y-auto overscroll-contain border-t border-line"
                >
                    {state.messages.map((message) => (
                        <li key={message.id} className="py-3 pr-2">
                            <div className="flex flex-wrap items-baseline gap-x-2">
                                <span className="font-semibold wrap-anywhere">{message.author.name}</span>
                                <time className="text-xs text-muted" dateTime={message.created_at}>
                                    {dateFormat.format(new Date(message.created_at))}
                                </time>
                            </div>
                            <p className="mt-1 text-sm whitespace-pre-wrap wrap-anywhere">{message.body}</p>
                        </li>
                    ))}
                </ul>
            )}
        </>
    );
}
