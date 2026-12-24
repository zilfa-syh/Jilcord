import type { Person } from '../chat/shared';

export type VoiceSignal = {
    conversation_id: string;
    sender_id: string;
    call_id: string;
    kind: 'invite' | 'accept' | 'offer' | 'answer' | 'end';
    sdp?: string;
};

export type Thread = {
    id: string;
    name: string;
    group: boolean;
    members: Person[];
    can_send: boolean;
    unread: boolean;
};

export type Letter = {
    id: string;
    author: Person;
    body: string;
    client_id: string;
    created_at: string;
};

export type Notice = {
    id: string;
    kind: 'request' | 'accepted' | 'group' | 'message';
    actor: Person;
    conversation_id: string | null;
    read: boolean;
    created_at: string;
};

export type SocialProps = {
    auth: { user: Person };
    friends: Person[];
    incoming: Person[];
    outgoing: Person[];
    blocks: Person[];
    conversations: Thread[];
    conversation: Thread | null;
    messages: Letter[];
    has_more: boolean;
    notifications: Notice[];
    unread_social: number;
};

export function peer(thread: Thread, userId: string) {
    return thread.group ? undefined : thread.members.find((person) => person.id !== userId);
}
export const stamp = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
});
