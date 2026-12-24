export type Person = { id: string; name: string; username: string };
export type Role = 'owner' | 'admin' | 'member';
export type Member = Person & { role: Role };
export type Community = { id: string; name: string; description: string; access_epoch: number; role: Role };
export type Channel = { id: string; name: string; topic: string; unread: boolean; history_revision: number };
export type Message = {
    pinned: boolean;
    reply: { id: string; body: string; name: string; deleted: boolean } | null;
    reactions: { emoji: string; count: number; mine: boolean }[];
    id: string;
    client_id: string;
    author: Person;
    body: string;
    created_at: string;
    edited_at: string | null;
    deleted_at: string | null;
    version: number;
};
export type WorkspaceProps = {
    unread_social: number;
    pins: Message[];
    media_enabled: boolean;
    auth: { user: Person };
    community: Community | null;
    communities: { id: string; name: string }[];
    channel: Channel | null;
    channels: Channel[];
    members: Member[];
    bans: Person[];
    messages: Message[];
    has_more: boolean;
};
export class RequestError extends Error {
    constructor(
        public status: number,
        message: string,
    ) {
        super(message);
    }
}

export async function request<T>(
    url: string,
    method = 'GET',
    data?: Record<string, unknown>,
    signal?: AbortSignal,
): Promise<T> {
    const token = document.cookie.match(/(?:^|; *)XSRF-TOKEN=([^;]+)/)?.[1];
    const response = await fetch(url, {
        method,
        signal,
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-XSRF-TOKEN': decodeURIComponent(token ?? ''),
        },
        body: data ? JSON.stringify(data) : undefined,
    });
    if (!response.ok || response.redirected)
        throw new RequestError(
            response.status,
            response.status === 429
                ? 'Terlalu banyak permintaan. Coba lagi sebentar.'
                : 'Permintaan gagal. Periksa koneksi atau muat ulang halaman.',
        );
    return (response.status === 204 ? null : await response.json()) as T;
}
