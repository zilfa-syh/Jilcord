import { router } from '@inertiajs/react';
import { useEffect } from 'react';
import { acquireEcho, releaseEcho } from './echo';

export function useSocial(userId: string) {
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
            leave = () => {
                echo.leave(channel);
                releaseEcho();
            };
            echo.private(channel).listen('.social.changed', refresh).subscribed(refresh);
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
}
