import { router } from '@inertiajs/react';
import { useEffect, useEffectEvent, useState } from 'react';
import { acquireEcho, releaseEcho } from './echo';
import type { VoiceSignal } from './components/social/types';
import type { RoomSignal } from './voice';

type Listeners = {
    voice?: (signal: VoiceSignal) => void;
    room?: (signal: RoomSignal) => void;
    changed?: () => void;
};

type Observer = Required<Listeners> & { status: (ready: boolean) => void };
const subscriptions = new Map<string, ReturnType<typeof subscribe>>();

function subscribe(userId: string) {
    const observers = new Set<Observer>();
    let disposed = false;
    let ready = false;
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

    function setStatus(connected: boolean) {
        ready = connected;
        for (const observer of observers) observer.status(connected);
    }

    async function connect() {
        const echo = await acquireEcho(() => disposed);
        if (!echo) return;
        if (disposed) {
            releaseEcho();
            return;
        }
        const channel = 'users.' + userId;
        const connection = echo.connector.pusher.connection;
        const offline = () => setStatus(false);
        const states = ['connecting', 'disconnected', 'unavailable', 'failed'];
        for (const state of states) connection.bind(state, offline);
        leave = () => {
            for (const state of states) connection.unbind(state, offline);
            echo.leave(channel);
            releaseEcho();
        };
        echo.private(channel)
            .listen('.social.changed', () => {
                refresh();
                for (const observer of observers) observer.changed();
            })
            .listen('.voice.signal', (signal: VoiceSignal) => {
                for (const observer of observers) observer.voice(signal);
            })
            .listen('.room.signal', (signal: RoomSignal) => {
                for (const observer of observers) observer.room(signal);
            })
            .subscribed(() => {
                if (disposed) return;
                setStatus(true);
                refresh();
            })
            .error(offline);
    }

    void connect().catch(() => {
        // Focus refresh still works without WebSockets.
    });
    window.addEventListener('focus', refresh);

    return (observer: Observer) => {
        observers.add(observer);
        observer.status(ready);
        return () => {
            observers.delete(observer);
            if (observers.size > 0) return;
            disposed = true;
            window.clearTimeout(timer);
            window.removeEventListener('focus', refresh);
            leave?.();
            subscriptions.delete(userId);
        };
    };
}

export function useSocial(userId: string, listeners: Listeners) {
    const [ready, setReady] = useState(false);
    const receive = useEffectEvent((signal: VoiceSignal) => listeners.voice?.(signal));
    const room = useEffectEvent((signal: RoomSignal) => listeners.room?.(signal));
    const changed = useEffectEvent(() => listeners.changed?.());
    useEffect(() => {
        let watch = subscriptions.get(userId);
        if (!watch) {
            watch = subscribe(userId);
            subscriptions.set(userId, watch);
        }
        return watch({ voice: receive, room, changed, status: setReady });
    }, [userId]);
    return ready;
}
