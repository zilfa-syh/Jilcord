import type EchoClient from 'laravel-echo';

let client: EchoClient<'reverb'> | undefined;
let consumers = 0;

// Share the connection while community presence and the personal inbox overlap.
export async function acquireEcho(disposed: () => boolean) {
    const key = import.meta.env.VITE_REVERB_APP_KEY;
    if (!key) return;
    const [{ default: Echo }, { default: Pusher }] = await Promise.all([import('laravel-echo'), import('pusher-js')]);
    if (disposed()) return;
    if (!client) {
        const port = Number(location.port);
        const token = document.cookie.match(/(?:^|; *)XSRF-TOKEN=([^;]+)/)?.[1];
        client = new Echo({
            broadcaster: 'reverb',
            auth: { headers: token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {} },
            Pusher,
            key,
            namespace: false,
            wsHost: location.hostname,
            wsPort: port || 80,
            wssPort: port || 443,
            forceTLS: location.protocol === 'https:',
            enabledTransports: ['ws', 'wss'],
            withoutInterceptors: true,
        });
    }
    consumers++;
    return client;
}
export function releaseEcho() {
    if (--consumers === 0) {
        client?.disconnect();
        client = undefined;
    }
}
