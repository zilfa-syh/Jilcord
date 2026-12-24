import type { Participant, Room, Track } from 'livekit-client';
import { Headphones, Maximize, Mic, MicOff, MonitorUp, PhoneOff, Video, VideoOff, Volume2, X } from 'lucide-react';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { request, RequestError } from './chat/shared';
import { microphoneError } from '../voiceDevices';

type Capture = 'microphone' | 'camera' | 'screen';
type Access = { url: string; token: string };
type Session = { abort: AbortController; room?: Room };

const captureLabels = {
    microphone: {
        on: 'Aktifkan mikrofon',
        off: 'Bisukan mikrofon',
        icon: MicOff,
        activeIcon: Mic,
    },
    camera: {
        on: 'Nyalakan kamera',
        off: 'Matikan kamera',
        error: 'Periksa izin kamera dan coba lagi.',
        icon: VideoOff,
        activeIcon: Video,
    },
    screen: {
        on: 'Bagikan layar',
        off: 'Hentikan berbagi layar',
        error: 'Gagal berbagi layar. Periksa izin berbagi dan coba lagi.',
        icon: MonitorUp,
        activeIcon: MonitorUp,
    },
};

function describe(participant: Participant, local: boolean) {
    return {
        id: participant.identity,
        name: participant.name || (local ? 'Anda' : 'Peserta'),
        speaking: participant.isSpeaking,
        mic: participant.isMicrophoneEnabled,
        audio: local ? [] : Array.from(participant.audioTrackPublications.values()),
        video: Array.from(participant.videoTrackPublications.values()).filter((publication) => !publication.isMuted),
    };
}

function roomView(room: Room) {
    return {
        participants: [
            describe(room.localParticipant, true),
            ...Array.from(room.remoteParticipants.values(), (participant) => describe(participant, false)),
        ],
        capture: {
            microphone: room.localParticipant.isMicrophoneEnabled,
            camera: room.localParticipant.isCameraEnabled,
            screen: room.localParticipant.isScreenShareEnabled,
        },
        playbackBlocked: !room.canPlaybackAudio,
    };
}

function stopSession(session: Session) {
    session.abort.abort();
    const room = session.room;
    if (!room) return;
    for (const publication of room.localParticipant.trackPublications.values()) publication.track?.stop();
    void room.disconnect().catch(() => {});
}

function AudioTrack({ track }: { track: Track }) {
    const player = useRef<HTMLAudioElement>(null);
    useEffect(() => {
        const element = player.current;
        if (!element) return;
        track.attach(element);
        return () => {
            track.detach(element);
        };
    }, [track]);
    return <audio ref={player} autoPlay />;
}

function VideoTrack({ track, label }: { track: Track; label: string }) {
    const player = useRef<HTMLVideoElement>(null);
    useEffect(() => {
        const element = player.current;
        if (!element) return;
        track.attach(element);
        return () => {
            track.detach(element);
        };
    }, [track]);
    return (
        <figure className="relative min-w-0 overflow-hidden rounded-lg bg-ink">
            <video
                ref={player}
                aria-label={label}
                autoPlay
                playsInline
                muted
                className="aspect-video w-full object-contain"
            />
            <figcaption className="flex min-w-0 items-center gap-1 pl-2 text-xs">
                <span className="flex-1 truncate" title={label}>
                    {label}
                </span>
                {document.fullscreenEnabled && (
                    <button
                        className="icon"
                        aria-label={'Perbesar ' + label}
                        onClick={() => void player.current?.requestFullscreen().catch(() => {})}
                    >
                        <Maximize size={14} />
                    </button>
                )}
            </figcaption>
        </figure>
    );
}

export default function MediaDock({
    endpoint,
    label,
    capacity,
    disabled = false,
    onSessionChange,
}: {
    endpoint: string;
    label: string;
    capacity: number;
    disabled?: boolean;
    onSessionChange?: (active: boolean) => void;
}) {
    const session = useRef<Session | null>(null);
    const [stage, setStage] = useState<'idle' | 'joining' | 'connected' | 'reconnecting'>('idle');
    const [view, setView] = useState<ReturnType<typeof roomView> | null>(null);
    const [pending, setPending] = useState<Capture | null>(null);
    const [error, setError] = useState('');

    function leave(message = '') {
        const current = session.current;
        if (!current) return;
        session.current = null;
        stopSession(current);
        onSessionChange?.(false);
        setView(null);
        setStage('idle');
        setPending(null);
        setError(message);
    }

    const pagehide = useEffectEvent(() => leave());
    const cleanup = useEffectEvent(() => {
        const current = session.current;
        if (!current) return;
        session.current = null;
        stopSession(current);
        onSessionChange?.(false);
    });
    useEffect(() => {
        window.addEventListener('pagehide', pagehide);
        return () => {
            window.removeEventListener('pagehide', pagehide);
            cleanup();
        };
    }, []);

    async function capture(current: Session, room: Room, source: Capture, enabled: boolean) {
        setError('');
        setPending(source);
        const participant = room.localParticipant;
        try {
            const publication = await (source === 'microphone'
                ? participant.setMicrophoneEnabled(enabled)
                : source === 'camera'
                  ? participant.setCameraEnabled(enabled)
                  : participant.setScreenShareEnabled(enabled, { audio: false }));
            if (session.current !== current) publication?.track?.stop();
        } catch (err) {
            if (session.current === current) {
                setError(source === 'microphone' ? microphoneError(err) : captureLabels[source].error);
            }
        } finally {
            if (session.current === current) {
                setView(roomView(room));
                setPending(null);
            }
        }
    }

    async function join() {
        if (session.current || disabled) return;
        if (!navigator.mediaDevices?.getUserMedia || !window.RTCPeerConnection) {
            setError('Gunakan HTTPS atau localhost dan peramban yang mendukung WebRTC.');
            return;
        }
        const current: Session = { abort: new AbortController() };
        session.current = current;
        onSessionChange?.(true);
        setStage('joining');
        setError('');
        try {
            const { Room, RoomEvent } = await import('livekit-client');
            if (session.current !== current) return;
            const access = await request<Access>(endpoint, 'POST', {}, current.abort.signal);
            if (session.current !== current) return;

            const room = new Room({ adaptiveStream: true, dynacast: true });
            current.room = room;
            let joined = false;
            const refresh = () => {
                if (session.current === current) setView(roomView(room));
            };
            for (const event of [
                RoomEvent.ParticipantConnected,
                RoomEvent.ParticipantDisconnected,
                RoomEvent.ParticipantNameChanged,
                RoomEvent.TrackSubscribed,
                RoomEvent.TrackUnsubscribed,
                RoomEvent.TrackMuted,
                RoomEvent.TrackUnmuted,
                RoomEvent.LocalTrackPublished,
                RoomEvent.LocalTrackUnpublished,
                RoomEvent.ActiveSpeakersChanged,
                RoomEvent.AudioPlaybackStatusChanged,
            ] as const)
                room.on(event, refresh);
            room.on(RoomEvent.Reconnecting, () => {
                if (session.current === current) setStage('reconnecting');
            });
            room.on(RoomEvent.Reconnected, () => {
                if (session.current !== current) return;
                setStage('connected');
                refresh();
            });
            room.on(RoomEvent.Disconnected, () => {
                if (session.current === current && joined) leave('Sambungan ruang suara terputus.');
            });

            await room.connect(access.url, access.token, { maxRetries: 0 });
            if (session.current !== current) return;
            joined = true;
            setStage('connected');
            refresh();
            await capture(current, room, 'microphone', true);
        } catch (err) {
            if (session.current !== current) return;
            const message =
                err instanceof RequestError && (err.status === 403 || err.status === 404)
                    ? 'Anda tidak memiliki akses ke ruang suara ini.'
                    : err instanceof RequestError && err.status === 429
                      ? err.message
                      : 'Gagal bergabung. Ruang mungkin penuh atau sambungan tidak tersedia.';
            leave(message);
        }
    }

    function toggle(source: Capture) {
        const current = session.current;
        if (!current?.room || !view || pending || stage !== 'connected') return;
        void capture(current, current.room, source, !view.capture[source]);
    }

    return (
        <section
            aria-label="Ruang suara"
            className="space-y-2 rounded-xl border border-line bg-panel px-2 py-2 text-xs"
        >
            <div className="flex min-w-0 flex-wrap items-center gap-2">
                {stage === 'idle' ? (
                    <button
                        className="flex min-h-9 shrink-0 items-center gap-2 rounded-lg bg-mint/10 px-2 font-bold text-mint hover:bg-mint/20 disabled:opacity-50"
                        type="button"
                        aria-label="Gabung ruang suara"
                        disabled={disabled}
                        onClick={() => void join()}
                    >
                        <Headphones size={16} />
                        Gabung suara
                    </button>
                ) : (
                    <>
                        <span role="status" className="font-bold text-mint">
                            {stage === 'joining'
                                ? 'Bergabung…'
                                : stage === 'reconnecting'
                                  ? 'Menyambungkan ulang…'
                                  : (view?.participants.length ?? 0) + '/' + capacity}
                        </span>
                        <button
                            type="button"
                            className="icon ml-auto bg-coral/15 text-coral"
                            title="Keluar ruang suara"
                            aria-label="Keluar ruang suara"
                            onClick={() => leave()}
                        >
                            <PhoneOff size={17} />
                        </button>
                    </>
                )}
                <span
                    className={'min-w-0 truncate text-muted ' + (stage === 'idle' ? 'flex-1' : 'order-first w-full')}
                    title={label}
                >
                    {label}
                </span>
            </div>
            {disabled && stage === 'idle' && <p className="text-muted">Akhiri panggilan pribadi untuk bergabung.</p>}
            {view && (
                <>
                    <div className="flex flex-wrap items-center gap-1">
                        {(['microphone', 'camera', 'screen'] as const).map((source) => {
                            if (source === 'screen' && !navigator.mediaDevices.getDisplayMedia) return null;
                            const item = captureLabels[source];
                            const enabled = view.capture[source];
                            const buttonLabel = enabled ? item.off : item.on;
                            const Icon = enabled ? item.activeIcon : item.icon;
                            return (
                                <button
                                    key={source}
                                    type="button"
                                    title={buttonLabel}
                                    aria-label={buttonLabel}
                                    className={'icon disabled:opacity-50 ' + (enabled ? 'bg-mint/10 text-mint' : '')}
                                    disabled={pending !== null || stage !== 'connected'}
                                    onClick={() => toggle(source)}
                                >
                                    <Icon size={17} />
                                </button>
                            );
                        })}
                        {view.playbackBlocked && (
                            <button
                                type="button"
                                className="inline-flex min-h-9 items-center gap-2 rounded-lg bg-amber-300/10 px-2 font-bold text-amber-200 hover:bg-amber-300/20"
                                aria-label="Putar suara"
                                title="Putar suara"
                                onClick={() => {
                                    const current = session.current;
                                    void current?.room?.startAudio().catch(() => {
                                        if (session.current === current) {
                                            setError('Peramban memblokir suara. Coba putar lagi.');
                                        }
                                    });
                                }}
                            >
                                <Volume2 size={17} />
                                Putar suara
                            </button>
                        )}
                    </div>
                    <ul aria-label="Peserta ruang suara" className="grid gap-1.5 sm:grid-cols-2 md:grid-cols-1">
                        {view.participants.map((participant) => {
                            const status = !participant.mic
                                ? 'Dibisukan'
                                : participant.speaking
                                  ? 'Berbicara'
                                  : 'Terhubung';
                            return (
                                <li
                                    key={participant.id}
                                    className="flex min-w-0 items-center gap-2"
                                    title={participant.name + ' · ' + status}
                                >
                                    <span
                                        role="img"
                                        aria-label={status}
                                        className={
                                            'size-2 shrink-0 rounded-full ' +
                                            (!participant.mic
                                                ? 'bg-coral'
                                                : participant.speaking
                                                  ? 'bg-mint ring-2 ring-mint/25'
                                                  : 'bg-muted/50')
                                        }
                                    />
                                    <span className="truncate">{participant.name}</span>
                                    {participant.audio.map(
                                        ({ track, trackSid }) => track && <AudioTrack track={track} key={trackSid} />,
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                    <div className="grid gap-2 sm:grid-cols-2 md:grid-cols-1">
                        {view.participants.flatMap((participant) =>
                            participant.video.map(
                                ({ track, trackSid, source }) =>
                                    track && (
                                        <VideoTrack
                                            track={track}
                                            key={trackSid}
                                            label={
                                                (source === 'screen_share' ? 'Layar ' : 'Kamera ') + participant.name
                                            }
                                        />
                                    ),
                            ),
                        )}
                    </div>
                </>
            )}
            {error && (
                <div role="alert" className="flex items-center justify-between gap-2 text-coral">
                    {error}
                    <button type="button" className="icon" aria-label="Tutup pesan suara" onClick={() => setError('')}>
                        <X size={15} />
                    </button>
                </div>
            )}
        </section>
    );
}
