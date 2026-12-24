import { acquireEcho, releaseEcho } from './echo';
import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

export function useRealtime(communityId?: string, epoch?: number, channelId?: string) {
    const [status, setStatus] = useState<'connected' | 'connecting' | 'offline'>('offline');
    const [online, setOnline] = useState(new Set<string>());
    const [typing, setTyping] = useState(false);
    const send = useRef<((id: string) => void) | undefined>(undefined);
    const active = useRef(channelId);
    useEffect(() => {
        active.current = channelId;
        setTyping(false);
    }, [channelId]);
    useEffect(() => {
        setOnline(new Set());
        setTyping(false);
        let typingTimer: number | undefined;
        const key = import.meta.env.VITE_REVERB_APP_KEY;
        if (!key || !communityId || !epoch) {
            setStatus('offline');
            return;
        }
        setStatus('connecting');
        let disposed = false;
        let disconnect: (() => void) | undefined;
        let timer: number | undefined;
        let loading = false;
        let dirty = false;

        // Coalesce bursts and catch changes made while the previous snapshot was in flight.
        function refresh() {
            if (disposed) return;
            dirty = true;
            if (loading || timer !== undefined) return;
            timer = window.setTimeout(() => {
                timer = undefined;
                dirty = false;
                loading = true;
                router.reload({
                    only: [
                        'communities',
                        'community',
                        'channels',
                        'channel',
                        'messages',
                        'pins',
                        'members',
                        'bans',
                        'has_more',
                    ],
                    onFinish: () => {
                        loading = false;
                        if (dirty) refresh();
                    },
                });
            }, 90);
        }

        async function connect() {
            const echo = await acquireEcho(() => disposed);
            if (!echo) return;
            if (disposed) {
                releaseEcho();
                return;
            }
            const connection = echo.connector.pusher.connection;
            const offline = () => {
                if (!disposed) {
                    setStatus('offline');
                    setOnline(new Set());
                }
            };
            connection.bind('disconnected', offline);
            connection.bind('unavailable', offline);
            connection.bind('failed', offline);
            const connecting = () => {
                if (!disposed) setStatus('connecting');
            };
            connection.bind('connecting', connecting);
            disconnect = () => {
                connection.unbind('disconnected', offline);
                connection.unbind('unavailable', offline);
                connection.unbind('failed', offline);
                connection.unbind('connecting', connecting);
                echo.leave(`members.${communityId}.${epoch}`);
                echo.leave(`communities.${communityId}.${epoch}`);
                releaseEcho();
            };
            type Member = { id: string };
            const members = echo.join(`members.${communityId}.${epoch}`);
            members.here((users: Member[]) => {
                if (!disposed) setOnline(new Set(users.map((u) => u.id)));
            });
            members.joining((user: Member) => {
                if (!disposed) setOnline((prev) => new Set(prev).add(user.id));
            });
            members.leaving((user: Member) => {
                if (!disposed)
                    setOnline((prev) => {
                        const next = new Set(prev);
                        next.delete(user.id);
                        return next;
                    });
            });
            members.listenForWhisper('typing', (data: { channel?: string } | null) => {
                if (disposed || !active.current || data?.channel !== active.current) return;
                setTyping(true);
                window.clearTimeout(typingTimer);
                typingTimer = window.setTimeout(() => setTyping(false), 2500);
            });
            let lastSent = 0;
            send.current = (id: string) => {
                if (connection.state !== 'connected' || Date.now() - lastSent < 1200) return;
                lastSent = Date.now();
                members.whisper('typing', { channel: id });
            };
            echo.private(`communities.${communityId}.${epoch}`)
                .listen('.community.changed', refresh)
                .error(offline)
                .subscribed(() => {
                    if (disposed) return;
                    setStatus('connected');
                    refresh();
                });
        }
        void connect().catch(() => {
            if (!disposed) {
                setStatus('offline');
                setOnline(new Set());
            }
        });
        window.addEventListener('focus', refresh);
        return () => {
            disposed = true;
            send.current = undefined;
            window.clearTimeout(typingTimer);
            window.clearTimeout(timer);
            window.removeEventListener('focus', refresh);
            disconnect?.();
        };
    }, [communityId, epoch]);
    return {
        status,
        online,
        typing,
        whisper: () => {
            if (channelId && status === 'connected') send.current?.(channelId);
        },
    };
}
