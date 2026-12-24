import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { Mic, MicOff, Phone, PhoneOff, Volume2, X } from 'lucide-react';
import { useSocial } from '../../useSocial';
import { request, type Person } from '../chat/shared';
import { peer, type SocialProps, type VoiceSignal } from './types';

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
    timer?: number;
    stream?: MediaStream;
    pc?: RTCPeerConnection;
};

function send(call: Session, kind: VoiceSignal['kind'], sdp?: string) {
    return request('/conversations/' + call.conversation + '/voice', 'POST', {
        call_id: call.id,
        kind,
        ...(sdp ? { sdp } : {}),
    });
}

async function localDescription(pc: RTCPeerConnection) {
    // Send one complete SDP because the private channel does not relay incremental ICE candidates.
    await pc.setLocalDescription();
    if (pc.iceGatheringState !== 'complete') {
        await new Promise<void>((resolve) => {
            const done = () => {
                window.clearTimeout(timeout);
                pc.onicegatheringstatechange = null;
                resolve();
            };
            const timeout = window.setTimeout(done, 8000);
            pc.onicegatheringstatechange = () => {
                if (pc.iceGatheringState === 'complete') done();
            };
        });
    }
    return pc.localDescription?.sdp;
}

export function useVoice({ auth, friends, conversation }: SocialProps) {
    const active = useRef<Session | null>(null);
    const audio = useRef<HTMLAudioElement>(null);
    const [view, setView] = useState<{ person: Person; stage: Stage } | null>(null);
    const [muted, setMuted] = useState(false);
    const [playbackBlocked, setPlaybackBlocked] = useState(false);
    const [error, setError] = useState('');
    const ready = useSocial(auth.user.id, receive);

    function end(message = '', notify?: boolean) {
        const call = active.current;
        if (!call) return;
        active.current = null;
        window.clearTimeout(call.timer);
        call.stream?.getTracks().forEach((track) => track.stop());
        call.pc?.close();
        if (audio.current) audio.current.srcObject = null;
        // Another tab might have accepted an invitation still ringing here.
        if (notify ?? call.expected !== 'decision') void send(call, 'end').catch(() => {});
        setView(null);
        setError(message);
        setMuted(false);
        setPlaybackBlocked(false);
    }

    const leave = useEffectEvent(() => end());
    useEffect(() => {
        window.addEventListener('pagehide', leave);
        return () => {
            window.removeEventListener('pagehide', leave);
            leave();
        };
    }, [auth.user.id, conversation?.id]);

    const checkAccess = useEffectEvent(() => {
        const call = active.current;
        if (!call) return;
        if (!ready) end('Sambungan panggilan terputus.');
        else if (!friends.some((friend) => friend.id === call.person.id)) end('Pertemanan berakhir.', false);
    });
    useEffect(() => {
        checkAccess();
    }, [ready, friends]);

    function deadline(call: Session) {
        window.clearTimeout(call.timer);
        call.timer = window.setTimeout(() => {
            if (active.current === call) end('Waktu panggilan habis.');
        }, 45000);
    }

    function begin(call: Session, stage: Stage) {
        active.current = call;
        setView({ person: call.person, stage });
        setError('');
        deadline(call);
    }

    function start() {
        if (active.current || !conversation?.can_send) return;
        const person = peer(conversation, auth.user.id);
        if (!person) return;
        if (!ready) return setError('Sambungan langsung belum tersedia. Coba lagi sebentar.');
        if (!navigator.mediaDevices?.getUserMedia || !window.RTCPeerConnection)
            return setError('Panggilan membutuhkan HTTPS atau localhost dan peramban yang mendukung WebRTC.');
        const call: Session = { id: crypto.randomUUID(), person, conversation: conversation.id, expected: 'accept' };
        begin(call, 'ringing');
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

    async function connect(call: Session, caller: boolean) {
        call.expected = null;
        setView({ person: call.person, stage: 'connecting' });
        deadline(call);
        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            if (call !== active.current) {
                stream.getTracks().forEach((track) => track.stop());
                return;
            }
            call.stream = stream;
            const stun = import.meta.env.VITE_STUN_URL;
            const pc = new RTCPeerConnection({ iceServers: stun ? [{ urls: stun }] : [] });
            call.pc = pc;
            for (const track of stream.getAudioTracks()) {
                track.onended = () => {
                    if (call === active.current) end('Mikrofon terputus.');
                };
                pc.addTrack(track, stream);
            }
            pc.ontrack = (event) => {
                if (call !== active.current || !audio.current || event.track.kind !== 'audio') return;
                audio.current.srcObject = new MediaStream([event.track]);
                void play();
            };
            pc.onconnectionstatechange = () => {
                if (call !== active.current) return;
                if (pc.connectionState === 'connected') {
                    window.clearTimeout(call.timer);
                    setView({ person: call.person, stage: 'connected' });
                } else if (['failed', 'disconnected', 'closed'].includes(pc.connectionState)) {
                    end('Sambungan suara terputus.');
                }
            };
            if (caller) {
                const offer = await localDescription(pc);
                if (call !== active.current) return;
                call.expected = 'answer';
                await send(call, 'offer', offer);
            } else {
                call.expected = 'offer';
                await send(call, 'accept');
            }
        } catch {
            if (call === active.current)
                end(call.stream ? 'Gagal menyambungkan panggilan.' : 'Periksa akses mikrofon dan coba lagi.');
        }
    }

    function receive(signal: VoiceSignal) {
        const call = active.current;
        if (signal.kind === 'invite' && !call) {
            const person = friends.find((friend) => friend.id === signal.sender_id);
            if (person)
                begin(
                    { id: signal.call_id, person, conversation: signal.conversation_id, expected: 'decision' },
                    'incoming',
                );
            return;
        }
        if (
            !call ||
            signal.sender_id !== call.person.id ||
            signal.call_id !== call.id ||
            signal.conversation_id !== call.conversation
        )
            return;
        if (signal.kind === 'end') return end('', false);
        if (signal.kind === 'offer' && call.expected === 'decision') return end('', false);
        if (signal.kind !== call.expected) return;
        if (signal.kind === 'accept') return void connect(call, true);
        const pc = call.pc;
        if (!pc || !signal.sdp) return;
        call.expected = null;
        void pc
            .setRemoteDescription({ type: signal.kind, sdp: signal.sdp })
            .then(async () => {
                if (call !== active.current || signal.kind !== 'offer') return;
                const answer = await localDescription(pc);
                if (call === active.current) await send(call, 'answer', answer);
            })
            .catch(() => {
                if (call === active.current) end('Gagal menyambungkan panggilan.');
            });
    }

    function accept() {
        const call = active.current;
        if (call?.expected === 'decision') void connect(call, false);
    }

    function toggleMute() {
        for (const track of active.current?.stream?.getAudioTracks() ?? []) track.enabled = muted;
        setMuted(!muted);
    }

    const incoming = view?.stage === 'incoming';
    const stopLabel = incoming ? 'Tolak panggilan' : 'Akhiri panggilan';
    const micLabel = muted ? 'Aktifkan mikrofon' : 'Bisukan mikrofon';
    const bar = view ? (
        <section
            className="flex items-center gap-2 border-b border-mint/20 bg-mint/10 px-3 py-2 md:px-6"
            aria-label="Panggilan suara"
        >
            <audio ref={audio} autoPlay />
            <div role="status" className="min-w-0 flex-1 text-sm">
                <p className="truncate font-bold">
                    {view.person.name} <span className="text-muted">@{view.person.username}</span>
                </p>
                <p className="text-xs text-mint">{stages[view.stage]}</p>
                {(incoming || view.stage === 'ringing') && (
                    <p className="text-xs text-muted">Lawan bicara dapat melihat alamat IP-mu saat terhubung.</p>
                )}
            </div>
            {incoming && (
                <button
                    className="icon bg-mint/15 text-mint"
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
    ) : error ? (
        <div
            className="flex items-center justify-between gap-2 bg-coral/10 px-3 text-sm text-coral md:px-6"
            role="alert"
        >
            {error}
            <button className="icon" aria-label="Tutup pesan panggilan" onClick={() => setError('')}>
                <X size={16} />
            </button>
        </div>
    ) : null;

    return { bar, start, calling: !!view };
}
