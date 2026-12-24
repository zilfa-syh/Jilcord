import { audioPeer } from '../../voice';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { Mic, MicOff, Phone, PhoneOff, Volume2, X } from 'lucide-react';
import { useSocial } from '../../useSocial';
import { request, RequestError, type Person } from '../chat/shared';
import { microphoneError } from '../../voiceDevices';
import { peer, type Thread, type VoiceInvite, type VoiceSignal } from './types';

const stages = {
    incoming: 'Panggilan masuk',
    ringing: 'Memanggil…',
    connecting: 'Menghubungkan…',
    connected: 'Terhubung',
};
type Stage = keyof typeof stages;
type Session = {
    id: string;
    conversation: string;
    person: Person;
    expected: 'accept' | 'offer' | 'answer' | 'decision' | null;
    receivedAt: number;
    inbound: RTCIceCandidateInit[];
    outbound: RTCIceCandidateInit[];
    description?: RTCSessionDescriptionInit;
    descriptionSent?: boolean;
    sendingCandidates?: boolean;
    timer?: number;
    accessTimer?: number;
    stream?: MediaStream;
    pc?: RTCPeerConnection;
};

const settled = new Map<string, number>();
const inviteTimeout = 30000;
const maxCandidates = 48;

function send(call: Session, kind: VoiceSignal['kind'], data: Record<string, unknown> = {}) {
    return request('/conversations/' + call.conversation + '/voice', 'POST', {
        call_id: call.id,
        kind,
        ...data,
    });
}

export function useVoice({
    user,
    conversation,
    friends,
    inMediaRoom = false,
}: {
    user: Person;
    conversation?: Thread | null;
    friends?: Person[];
    inMediaRoom?: boolean;
}) {
    const active = useRef<Session | null>(null);
    const audio = useRef<HTMLAudioElement>(null);
    const desktopAlert = useRef<Notification | null>(null);
    const [view, setView] = useState<{ person: Person; stage: Stage } | null>(null);
    const [muted, setMuted] = useState(false);
    const [playbackBlocked, setPlaybackBlocked] = useState(false);
    const [error, setError] = useState('');
    const [offerDesktopAlerts, setOfferDesktopAlerts] = useState(false);
    const ready = useSocial(user.id, { voice: receive, changed: verifyAccess });

    function remember(callID: string) {
        const now = Date.now();
        for (const [id, expiry] of settled) if (expiry <= now) settled.delete(id);
        settled.set(user.id + ':' + callID, now + inviteTimeout);
    }

    function end(message = '', notify?: boolean) {
        const call = active.current;
        if (!call) return;
        active.current = null;
        desktopAlert.current?.close();
        desktopAlert.current = null;
        remember(call.id);
        window.clearTimeout(call.timer);
        window.clearTimeout(call.accessTimer);
        call.stream?.getTracks().forEach((track) => track.stop());
        call.pc?.close();
        if (audio.current) audio.current.srcObject = null;
        // Unmounting a tab with a pending invite must leave other tabs able to answer.
        if (notify ?? call.expected !== 'decision') void send(call, 'end').catch(() => {});
        setView(null);
        setError(message);
        setMuted(false);
        setPlaybackBlocked(false);
    }

    const leave = useEffectEvent(() => {
        desktopAlert.current?.close();
        desktopAlert.current = null;
        const call = active.current;
        if (call?.expected === 'decision') {
            active.current = null;
            window.clearTimeout(call.timer);
            window.clearTimeout(call.accessTimer);
            setView(null);
        } else {
            end();
        }
    });
    useEffect(() => {
        window.addEventListener('pagehide', leave);
        return () => {
            window.removeEventListener('pagehide', leave);
            leave();
        };
    }, [user.id]);

    useEffect(() => {
        setOfferDesktopAlerts('Notification' in window && Notification.permission === 'default');
        function dismissAlert() {
            if (document.visibilityState === 'visible') {
                desktopAlert.current?.close();
                desktopAlert.current = null;
            }
        }
        document.addEventListener('visibilitychange', dismissAlert);
        return () => document.removeEventListener('visibilitychange', dismissAlert);
    }, []);

    async function enableDesktopAlerts() {
        try {
            setOfferDesktopAlerts((await Notification.requestPermission()) === 'default');
        } catch {
            setOfferDesktopAlerts(false);
        }
    }

    const checkAccess = useEffectEvent(() => {
        const call = active.current;
        if (call && friends && !friends.some((friend) => friend.id === call.person.id))
            end('Pertemanan berakhir.', false);
    });
    useEffect(() => {
        checkAccess();
    }, [friends]);

    function verifyAccess() {
        const call = active.current;
        if (!call?.pc || call.accessTimer !== undefined) return;
        call.accessTimer = window.setTimeout(() => {
            call.accessTimer = undefined;
            if (active.current !== call) return;
            void request(
                '/conversations/' + call.conversation + '/voice/access',
                'GET',
                undefined,
                AbortSignal.timeout(3000),
            ).catch((err: unknown) => {
                if (active.current === call && err instanceof RequestError && [401, 403, 404].includes(err.status))
                    end('Akses panggilan berakhir.', false);
            });
        }, 800);
    }

    const checkServerAccess = useEffectEvent(verifyAccess);

    function deadline(call: Session, timeout: number) {
        window.clearTimeout(call.timer);
        call.timer = window.setTimeout(() => {
            if (active.current === call)
                end('Waktu panggilan habis.', call.expected !== 'decision' && call.expected !== 'accept');
        }, timeout);
    }

    function begin(id: string, thread: string, person: Person, expected: 'decision' | 'accept', timeout: number) {
        const call: Session = {
            id,
            conversation: thread,
            person,
            expected,
            receivedAt: performance.now(),
            inbound: [],
            outbound: [],
        };
        active.current = call;
        setView({ person, stage: expected === 'decision' ? 'incoming' : 'ringing' });
        setError('');
        deadline(call, timeout);
        return call;
    }

    function displayInvite(invite: VoiceInvite) {
        const remaining = Date.parse(invite.expires_at) - Date.now();
        if (
            active.current ||
            !invite.sender ||
            invite.sender.id !== invite.sender_id ||
            invite.sender_id === user.id ||
            !Number.isFinite(remaining) ||
            remaining <= 0 ||
            (settled.get(user.id + ':' + invite.call_id) ?? 0) > Date.now()
        )
            return;
        begin(invite.call_id, invite.conversation_id, invite.sender, 'decision', Math.min(remaining, inviteTimeout));
        if (
            document.visibilityState !== 'hidden' ||
            !('Notification' in window) ||
            Notification.permission !== 'granted'
        )
            return;
        try {
            const notice = new Notification('Panggilan Jilcord', {
                body: invite.sender.name + ' menelepon.',
                tag: 'jilcord-' + invite.call_id,
            });
            desktopAlert.current = notice;
            notice.onclick = () => {
                window.focus();
                notice.close();
            };
        } catch {
            // Some browsers only support notifications through a service worker.
        }
    }

    const syncInvites = useEffectEvent((invites: VoiceInvite[], requestedAt: number) => {
        const call = active.current;
        if (
            call?.expected === 'decision' &&
            call.receivedAt < requestedAt &&
            !invites.some((invite) => invite.call_id === call.id)
        )
            end('', false);
        for (const invite of invites) {
            if (active.current) break;
            displayInvite(invite);
        }
    });

    useEffect(() => {
        const controller = new AbortController();
        let loading = false;
        async function refresh() {
            if (loading || document.visibilityState === 'hidden') return;
            loading = true;
            checkServerAccess();
            const requestedAt = performance.now();
            try {
                const invites = await request<VoiceInvite[]>('/voice/incoming', 'GET', undefined, controller.signal);
                if (!controller.signal.aborted && Array.isArray(invites)) syncInvites(invites, requestedAt);
            } catch {
                // Reconnect and the next visible poll can recover a pending invite.
            } finally {
                loading = false;
            }
        }
        function update() {
            void refresh();
        }
        update();
        window.addEventListener('focus', update);
        document.addEventListener('visibilitychange', update);
        const timer = window.setInterval(() => void refresh(), ready ? 12000 : 5000);
        return () => {
            controller.abort();
            window.clearInterval(timer);
            window.removeEventListener('focus', update);
            document.removeEventListener('visibilitychange', update);
        };
    }, [user.id, ready]);

    function supported() {
        return !!navigator.mediaDevices?.getUserMedia && !!window.RTCPeerConnection;
    }

    function start() {
        if (active.current || !conversation?.can_send || inMediaRoom) return;
        const person = peer(conversation, user.id);
        if (!person) return;
        if (!ready) return setError('Layanan panggilan sedang tersambung ulang. Coba lagi sebentar.');
        if (!supported())
            return setError('Panggilan membutuhkan HTTPS atau localhost dan peramban yang mendukung WebRTC.');
        const call = begin(crypto.randomUUID(), conversation.id, person, 'accept', inviteTimeout);
        void send(call, 'invite').catch(() => {
            if (active.current === call) end('Gagal memulai panggilan. Coba lagi sebentar.', false);
        });
    }

    async function play() {
        const call = active.current;
        try {
            await audio.current?.play();
            if (call === active.current) setPlaybackBlocked(false);
        } catch {
            if (call === active.current) setPlaybackBlocked(true);
        }
    }

    async function flushCandidates(call: Session) {
        if (!call.descriptionSent || call.sendingCandidates) return;
        call.sendingCandidates = true;
        try {
            while (active.current === call && call.outbound.length > 0) {
                const candidate = call.outbound.shift();
                await send(call, 'candidate', { candidate }).catch(() => {});
            }
        } finally {
            call.sendingCandidates = false;
        }
    }

    async function sendDescription(call: Session, pc: RTCPeerConnection, kind: 'offer' | 'answer') {
        await pc.setLocalDescription();
        if (active.current !== call) return;
        const sdp = pc.localDescription?.sdp;
        if (!sdp) throw new Error('Deskripsi suara tidak tersedia.');
        await send(call, kind, { sdp });
        call.descriptionSent = true;
        void flushCandidates(call);
    }

    async function addCandidate(pc: RTCPeerConnection, candidate: RTCIceCandidateInit) {
        // A candidate can expire while the peers negotiate or change networks.
        await pc.addIceCandidate(candidate).catch(() => {});
    }

    async function applyDescription(call: Session) {
        const pc = call.pc;
        const description = call.description;
        if (!pc || !description || active.current !== call) return;
        call.description = undefined;
        try {
            await pc.setRemoteDescription(description);
            for (const candidate of call.inbound.splice(0)) {
                if (active.current !== call) return;
                await addCandidate(pc, candidate);
            }
            if (active.current === call && description.type === 'offer') await sendDescription(call, pc, 'answer');
        } catch {
            if (active.current === call) end('Gagal menyambungkan panggilan.');
        }
    }

    async function connect(call: Session, caller: boolean) {
        desktopAlert.current?.close();
        desktopAlert.current = null;
        call.expected = caller ? 'answer' : 'offer';
        setView({ person: call.person, stage: 'connecting' });
        deadline(call, 30000);
        try {
            if (!caller) await send(call, 'accept');
        } catch (err) {
            if (call === active.current)
                end(
                    err instanceof RequestError && err.status === 409
                        ? 'Panggilan sudah dijawab atau berakhir.'
                        : 'Gagal menerima panggilan.',
                    false,
                );
            return;
        }
        if (active.current !== call) return;

        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            if (call !== active.current) {
                stream.getTracks().forEach((track) => track.stop());
                return;
            }
            if (!stream.getAudioTracks().length) throw new DOMException('Mikrofon tidak ditemukan.', 'NotFoundError');
            call.stream = stream;
        } catch (err) {
            if (active.current === call) end(microphoneError(err));
            return;
        }

        try {
            const pc = await audioPeer();
            if (active.current !== call) {
                pc.close();
                return;
            }
            call.pc = pc;
            for (const track of call.stream.getAudioTracks()) {
                track.onended = () => {
                    if (active.current === call) end('Mikrofon terputus.');
                };
                pc.addTrack(track, call.stream);
            }
            pc.ontrack = ({ track }) => {
                if (call !== active.current || !audio.current || track.kind !== 'audio') return;
                audio.current.srcObject = new MediaStream([track]);
                void play();
            };
            pc.onicecandidate = ({ candidate }) => {
                if (call !== active.current || !candidate || call.outbound.length >= maxCandidates) return;
                const data = candidate.toJSON();
                if (!data.candidate || (data.sdpMid == null && data.sdpMLineIndex == null)) return;
                call.outbound.push(data);
                void flushCandidates(call);
            };
            pc.onconnectionstatechange = () => {
                if (call !== active.current) return;
                if (pc.connectionState === 'connected') {
                    window.clearTimeout(call.timer);
                    setView({ person: call.person, stage: 'connected' });
                } else if (pc.connectionState === 'disconnected') {
                    setView({ person: call.person, stage: 'connecting' });
                    deadline(call, 8000);
                } else if (pc.connectionState === 'failed' || pc.connectionState === 'closed') {
                    end('Sambungan suara terputus.');
                }
            };
            if (caller) await sendDescription(call, pc, 'offer');
            else await applyDescription(call);
        } catch {
            if (call === active.current) end('Gagal menyambungkan panggilan.');
        }
    }

    function receive(signal: VoiceSignal) {
        if (signal.kind === 'invite') {
            displayInvite(signal);
            return;
        }
        if (signal.kind === 'end') remember(signal.call_id);
        const call = active.current;
        if (
            !call ||
            signal.sender_id !== call.person.id ||
            signal.call_id !== call.id ||
            signal.conversation_id !== call.conversation
        )
            return;
        if (signal.kind === 'end' || (signal.kind === 'offer' && call.expected === 'decision')) return end('', false);
        if (signal.kind === 'candidate') {
            if (call.pc?.remoteDescription) void addCandidate(call.pc, signal.candidate);
            else if (call.inbound.length < maxCandidates) call.inbound.push(signal.candidate);
            return;
        }
        if (signal.kind !== call.expected) return;
        if (signal.kind === 'accept') return void connect(call, true);
        if (signal.kind === 'offer' || signal.kind === 'answer') {
            call.expected = null;
            call.description = { type: signal.kind, sdp: signal.sdp };
            void applyDescription(call);
        }
    }

    function accept() {
        const call = active.current;
        if (inMediaRoom || !ready || call?.expected !== 'decision') return;
        if (!supported()) {
            end('Panggilan membutuhkan HTTPS atau localhost dan peramban yang mendukung WebRTC.');
            return;
        }
        void connect(call, false);
    }

    function toggleMute() {
        for (const track of active.current?.stream?.getAudioTracks() ?? []) track.enabled = muted;
        setMuted(!muted);
    }

    const incoming = view?.stage === 'incoming';
    const stopLabel = incoming ? 'Tolak panggilan' : 'Akhiri panggilan';
    const micLabel = muted ? 'Aktifkan mikrofon' : 'Bisukan mikrofon';
    const canStart = !!conversation?.can_send && !conversation.group;
    const controls = view ? (
        <section className="flex flex-wrap items-center gap-1 rounded-lg bg-mint/10 p-2" aria-label="Panggilan suara">
            <audio ref={audio} autoPlay onPlaying={() => setPlaybackBlocked(false)} />
            <div role="status" className="w-full min-w-0 text-sm">
                <p className="truncate font-bold">
                    {view.person.name} <span className="text-muted">@{view.person.username}</span>
                </p>
                <p className="text-xs text-mint">{stages[view.stage]}</p>
                {incoming && inMediaRoom && (
                    <p className="text-xs text-muted">Keluar dari ruang suara untuk menerima panggilan.</p>
                )}
                {incoming && !ready && <p className="text-xs text-muted">Menunggu sambungan layanan panggilan…</p>}
                {(incoming || view.stage === 'ringing') && (
                    <p className="text-xs text-muted">Lawan bicara dapat melihat alamat IP-mu saat terhubung.</p>
                )}
            </div>
            {incoming && (
                <button
                    className="icon bg-mint/15 text-mint disabled:opacity-50"
                    disabled={inMediaRoom || !ready}
                    onClick={accept}
                    title="Terima panggilan"
                    aria-label="Terima panggilan"
                >
                    <Phone size={18} />
                </button>
            )}
            {playbackBlocked && (
                <button className="icon" onClick={() => void play()} title="Putar suara" aria-label="Putar suara">
                    <Volume2 size={18} />
                </button>
            )}
            {view.stage === 'connected' && (
                <button className="icon" aria-label={micLabel} title={micLabel} onClick={toggleMute}>
                    {muted ? <MicOff className="text-coral" size={18} /> : <Mic size={18} />}
                </button>
            )}
            <button
                className="icon bg-coral/15 text-coral"
                aria-label={stopLabel}
                title={stopLabel}
                onClick={() => end('', true)}
            >
                <PhoneOff size={18} />
            </button>
        </section>
    ) : canStart || error ? (
        <>
            {canStart && (
                <button
                    className="flex min-h-9 items-center gap-2 rounded-lg bg-mint/10 px-2 text-xs font-bold text-mint hover:bg-mint/20"
                    aria-label="Mulai panggilan suara"
                    disabled={inMediaRoom}
                    onClick={start}
                >
                    <Phone size={16} />
                    Mulai panggilan suara
                </button>
            )}
            {error && (
                <div className="flex items-center justify-between gap-2 px-1 text-xs text-coral" role="alert">
                    {error}
                    <button className="icon" aria-label="Tutup pesan panggilan" onClick={() => setError('')}>
                        <X size={16} />
                    </button>
                </div>
            )}
        </>
    ) : null;

    const notificationSettings = offerDesktopAlerts && (
        <button type="button" className="textlink px-2 py-1 text-xs" onClick={() => void enableDesktopAlerts()}>
            Aktifkan notifikasi panggilan
        </button>
    );

    return { controls, notificationSettings, ready, calling: !!view };
}
