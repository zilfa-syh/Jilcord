import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { Headphones, Mic, MicOff, PhoneOff, Volume2, X } from 'lucide-react';
import { useSocial } from '../../useSocial';
import { VoiceRoom, type Seat } from './voiceRoom';

function Participant({ seat, self, muted }: { seat: Seat; self: boolean; muted: boolean }) {
    const player = useRef<HTMLAudioElement>(null);
    const meter = useRef<AudioContext | null>(null);
    const [speaking, setSpeaking] = useState(false);
    const [blocked, setBlocked] = useState(false);
    const stream = seat.stream;
    useEffect(() => {
        if (!stream) return;
        const audio = player.current;
        if (audio) {
            audio.srcObject = stream;
            void audio.play().catch(() => {
                if (audio.srcObject === stream) setBlocked(true);
            });
        }
        let monitor: number | undefined;
        try {
            const context = new AudioContext();
            meter.current = context;
            const analyser = context.createAnalyser();
            context.createMediaStreamSource(stream).connect(analyser);
            analyser.fftSize = 512;
            const samples = new Uint8Array(analyser.fftSize);
            monitor = window.setInterval(() => {
                analyser.getByteTimeDomainData(samples);
                setSpeaking(samples.some((value) => Math.abs(value - 128) > 8));
            }, 160);
        } catch {
            // Audio playback works without the optional speaking meter.
        }
        return () => {
            if (audio) audio.srcObject = null;
            window.clearInterval(monitor);
            void meter.current?.close().catch(() => {});
            meter.current = null;
        };
    }, [stream]);

    const active = speaking && !muted && !seat.failed;
    const state = seat.failed
        ? 'Gagal terhubung'
        : !stream
          ? 'Menghubungkan'
          : muted
            ? 'Dibisukan'
            : active
              ? 'Berbicara'
              : 'Terhubung';
    return (
        <li className="flex min-w-0 items-center gap-1.5" title={seat.name + ' · ' + state}>
            {!self && <audio ref={player} autoPlay onPlaying={() => setBlocked(false)} />}
            <span
                role="img"
                aria-label={state}
                className={
                    'size-2 shrink-0 rounded-full ' +
                    (seat.failed || muted ? 'bg-coral' : active ? 'bg-mint ring-2 ring-mint/25' : 'bg-muted/50')
                }
            />
            <span className={'truncate ' + (active ? 'text-mint' : 'text-muted')}>@{seat.username}</span>
            {blocked && (
                <button
                    className="icon"
                    aria-label={'Putar suara ' + seat.username}
                    onClick={() => {
                        void meter.current?.resume().catch(() => {});
                        void player.current
                            ?.play()
                            .then(() => setBlocked(false))
                            .catch(() => {});
                    }}
                >
                    <Volume2 size={16} />
                </button>
            )}
        </li>
    );
}

export function useVoiceRoom(
    userId: string,
    channel?: string,
    { disabled = false, onSessionChange }: { disabled?: boolean; onSessionChange?: (active: boolean) => void } = {},
) {
    const room = useRef<VoiceRoom | null>(null);
    const [seats, setSeats] = useState<Seat[] | null>(null);
    const [muted, setMuted] = useState(false);
    const [error, setError] = useState('');
    const ready = useSocial(userId, { room: (signal) => void room.current?.receive(signal) });

    function leave(message = '') {
        if (room.current) onSessionChange?.(false);
        room.current?.close();
        room.current = null;
        setSeats(null);
        setMuted(false);
        setError(message);
    }

    const cleanup = useEffectEvent(() => leave());
    useEffect(() => {
        window.addEventListener('pagehide', cleanup);
        return () => {
            window.removeEventListener('pagehide', cleanup);
            cleanup();
        };
    }, [userId, channel]);

    const offline = useEffectEvent(() => {
        if (room.current) leave('Sambungan ruang suara terputus.');
    });
    useEffect(() => {
        if (!ready) offline();
    }, [ready]);

    function join() {
        if (!channel || room.current || disabled) return;
        if (!ready) return setError('Sambungan langsung belum tersedia. Coba lagi sebentar.');
        if (!navigator.mediaDevices?.getUserMedia || !window.RTCPeerConnection)
            return setError('Gunakan HTTPS atau localhost dan peramban yang mendukung WebRTC.');
        setError('');
        setSeats([]);
        room.current = new VoiceRoom(channel, setSeats, leave);
        onSessionChange?.(true);
        void room.current.join();
    }

    return (
        <section aria-label="Ruang suara" className="rounded-xl border border-line bg-panel px-2 py-1.5 text-xs">
            {seats ? (
                <div className="flex flex-wrap items-center gap-2">
                    <span role="status" className="font-bold text-mint">
                        {seats.length ? seats.length + '/4' : 'Bergabung…'}
                    </span>
                    <ul aria-label="Peserta ruang suara" className="order-last grid w-full grid-cols-2 gap-2">
                        {seats.map((seat) => (
                            <Participant
                                key={seat.session_id}
                                seat={seat}
                                self={seat.id === userId}
                                muted={seat.id === userId && muted}
                            />
                        ))}
                    </ul>
                    <button
                        className="icon ml-auto"
                        disabled={!seats.length}
                        title={muted ? 'Aktifkan mikrofon' : 'Bisukan mikrofon'}
                        aria-label={muted ? 'Aktifkan mikrofon' : 'Bisukan mikrofon'}
                        onClick={() => {
                            room.current?.mute(!muted);
                            setMuted(!muted);
                        }}
                    >
                        {muted ? <MicOff className="text-coral" size={17} /> : <Mic size={17} />}
                    </button>
                    <button
                        className="icon bg-coral/10 text-coral"
                        aria-label="Keluar ruang suara"
                        title="Keluar ruang suara"
                        onClick={() => leave()}
                    >
                        <PhoneOff size={17} />
                    </button>
                </div>
            ) : (
                <div className="flex flex-wrap items-center gap-2">
                    <button
                        className="flex min-h-9 shrink-0 items-center gap-2 rounded-lg bg-mint/10 px-2 font-bold text-mint hover:bg-mint/20"
                        aria-label="Gabung ruang suara"
                        disabled={disabled}
                        onClick={join}
                    >
                        <Headphones size={16} />
                        <span>Gabung suara</span>
                    </button>
                    <p className="text-muted">
                        {disabled
                            ? 'Akhiri panggilan pribadi untuk bergabung.'
                            : 'Maks. 4 orang. Peserta, termasuk akun yang diblokir, dapat melihat IP-mu.'}
                    </p>
                </div>
            )}
            {error && (
                <div role="alert" className="flex items-center justify-between gap-1 text-coral">
                    {error}
                    <button className="icon" aria-label="Tutup pesan suara" onClick={() => setError('')}>
                        <X size={15} />
                    </button>
                </div>
            )}
        </section>
    );
}
