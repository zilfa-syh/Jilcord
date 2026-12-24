import { router } from '@inertiajs/react';
import { useEffect, useEffectEvent, useState } from 'react';
import { acquireEcho, releaseEcho } from './echo';
import type { VoiceSignal } from './components/social/types';
import type { RoomSignal } from './voice';

type Listeners = {
    voice?: (signal: VoiceSignal) => void;
    room?: (signal: RoomSignal) => void;
};

export function useSocial(userId: string, listeners: Listeners) {
    const [ready, setReady] = useState(false);
    const receive = useEffectEvent((signal: VoiceSignal) => listeners.voice?.(signal));
    const room = useEffectEvent((signal: RoomSignal) => listeners.room?.(signal));
    useEffect(() => {
        let disposed = false;
        let loading = false;
        let dirty = false;
        let timer: number | undefined;
        let leave: (() => void) | undefined;
        function refresh() {
            if (disposed) return;
            dirty = true;
            if (loading || timer !== undefined) return;
            timer = window.setTimeout(() => {
                timer = undefined;
                dirty = false;
                loading = true;
                router.reload({
                    only: location.pathname.startsWith('/social') ? [] : ['unread_social'],
                    onFinish() {
                        loading = false;
                        if (dirty) refresh();
                    },
                });
            }, 100);
        }
        async function subscribe() {
            const echo = await acquireEcho(() => disposed);
            if (!echo) return;
            if (disposed) {
                releaseEcho();
                return;
            }
            const channel = 'users.' + userId;
            const connection = echo.connector.pusher.connection;
            const offline = () => {
                if (!disposed) setReady(false);
            };
            const states = ['connecting', 'disconnected', 'unavailable', 'failed'];
            for (const state of states) connection.bind(state, offline);
            leave = () => {
                for (const state of states) connection.unbind(state, offline);
                echo.leave(channel);
                releaseEcho();
            };
            echo.private(channel)
                .listen('.social.changed', refresh)
                .listen('.voice.signal', (signal: VoiceSignal) => {
                    if (!disposed) receive(signal);
                })
                .listen('.room.signal', (signal: RoomSignal) => {
                    if (!disposed) room(signal);
                })
                .subscribed(() => {
                    if (!disposed) setReady(true);
                    refresh();
                })
                .error(offline);
        }
        void subscribe().catch(() => {
            /* Focus refresh still works without WebSockets. */
        });
        window.addEventListener('focus', refresh);
        return () => {
            disposed = true;
            window.clearTimeout(timer);
            window.removeEventListener('focus', refresh);
            leave?.();
        };
    }, [userId]);
    return ready;
}
