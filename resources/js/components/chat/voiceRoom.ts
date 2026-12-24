import { audioPeer, localDescription, type RoomSignal } from '../../voice';
import { microphoneError } from '../../voiceDevices';
import { request, RequestError, type Person } from './shared';

type Participant = Person & { session_id: string };
type Roster = { participants: Participant[] };
type Peer = { pc: RTCPeerConnection; started: number; stream?: MediaStream };
export type Seat = Participant & { stream?: MediaStream; failed?: boolean };

export class VoiceRoom {
    private readonly id = crypto.randomUUID();
    private readonly peers = new Map<string, Peer>();
    private readonly negotiating = new Set<string>();
    private roster: Participant[] = [];
    private stream?: MediaStream;
    private closed = false;
    private joined?: Promise<Roster>;
    private refresh?: Promise<void>;
    private interval?: number;
    private expires?: number;
    private validUntil = 0;

    constructor(
        private channel: string,
        private update: (seats: Seat[]) => void,
        private failed: (message: string) => void,
    ) {}

    private post<T>(action: string, data: Record<string, string> = {}) {
        return request<T>('/channels/' + this.channel + '/voice/' + action, 'POST', { session_id: this.id, ...data });
    }

    private show() {
        if (this.closed) return;
        this.update(
            this.roster.map((person) => {
                const peer = this.peers.get(person.session_id);
                return {
                    ...person,
                    stream: person.session_id === this.id ? this.stream : peer?.stream,
                    failed: peer?.pc.connectionState === 'closed',
                };
            }),
        );
    }

    async join() {
        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            if (this.closed) {
                stream.getTracks().forEach((track) => track.stop());
                return;
            }
            const microphone = stream.getAudioTracks()[0];
            if (!microphone) throw new DOMException('Mikrofon tidak ditemukan.', 'NotFoundError');
            this.stream = stream;
            microphone.onended = () => this.failed('Mikrofon terputus.');
            this.deadline(Date.now());
            this.joined = this.post<Roster>('join');
            const { participants } = await this.joined;
            if (this.closed) {
                this.leave();
                return;
            }
            if (Date.now() >= this.validUntil) return this.failed('Sesi suara kedaluwarsa.');
            this.roster = participants;
            this.show();
            this.interval = window.setInterval(() => void this.pulse(), 8000);
            // Only the newcomer offers, so simultaneous joins don't negotiate twice.
            for (const member of participants) {
                if (member.session_id !== this.id) void this.negotiate(member.session_id);
            }
        } catch (error) {
            if (this.closed) return;
            if (error instanceof RequestError && error.status === 409)
                this.failed('Ruang penuh atau kamu sudah bergabung di tab lain.');
            else this.failed(this.stream ? 'Gagal bergabung. Periksa koneksi dan izin kanal.' : microphoneError(error));
        }
    }

    private deadline(sent: number) {
        // Count network latency against the 30-second server lease.
        this.validUntil = sent + 28000;
        window.clearTimeout(this.expires);
        this.expires = window.setTimeout(() => this.failed('Sesi suara kedaluwarsa.'), this.validUntil - Date.now());
    }

    private pulse() {
        if (this.closed) return;
        const sent = Date.now();
        if (sent >= this.validUntil) return this.failed('Sesi suara kedaluwarsa.');
        this.refresh ??= this.post<Roster>('pulse')
            .then(({ participants }) => {
                if (this.closed) return;
                if (Date.now() >= this.validUntil) return this.failed('Sesi suara kedaluwarsa.');
                this.deadline(sent);
                this.roster = participants;
                for (const [id, peer] of this.peers) {
                    if (!participants.some((member) => member.session_id === id)) {
                        this.peers.delete(id);
                        peer.pc.close();
                    } else if (peer.pc.connectionState !== 'connected' && Date.now() - peer.started > 22000) {
                        peer.pc.close();
                        peer.stream = undefined;
                    }
                }
                this.show();
            })
            .catch(() => {
                if (!this.closed) this.failed('Sesi suara berakhir. Periksa koneksi dan izin kanal.');
            })
            .finally(() => {
                this.refresh = undefined;
            });
        return this.refresh;
    }

    async receive(signal: RoomSignal) {
        if (this.closed || signal.channel_id !== this.channel || signal.target_session !== this.id || !this.joined)
            return;
        const remote = signal.session_id;
        const matches = () => this.roster.some((p) => p.session_id === remote && p.id === signal.sender_id);
        if (signal.kind === 'offer') {
            await this.joined.catch(() => {});
            if (this.closed || this.peers.has(remote)) return;
            if (!matches()) {
                await this.refresh;
                if (!matches()) await this.pulse();
            }
            if (matches()) await this.negotiate(remote, signal.sdp);
        } else if (signal.kind === 'answer' && matches()) {
            const peer = this.peers.get(remote);
            if (peer?.pc.signalingState !== 'have-local-offer') return;
            try {
                await peer.pc.setRemoteDescription({ type: 'answer', sdp: signal.sdp });
            } catch {
                this.disconnect(remote);
            }
        }
    }

    private disconnect(remote: string) {
        const peer = this.peers.get(remote);
        if (!peer) return;
        peer.pc.close();
        peer.stream = undefined;
        this.show();
    }

    private async negotiate(remote: string, offer?: string) {
        const stream = this.stream;
        if (this.closed || !stream || this.peers.has(remote) || this.negotiating.has(remote)) return;
        this.negotiating.add(remote);
        try {
            const pc = await audioPeer();
            if (this.closed || !this.roster.some((person) => person.session_id === remote)) {
                pc.close();
                return;
            }
            const peer: Peer = { pc, started: Date.now() };
            this.peers.set(remote, peer);
            pc.ontrack = ({ track }) => {
                if (track.kind !== 'audio') return;
                peer.stream = new MediaStream([track]);
                this.show();
            };
            pc.onconnectionstatechange = () => {
                if (pc.connectionState === 'failed') this.disconnect(remote);
            };
            for (const track of stream.getAudioTracks()) pc.addTrack(track, stream);
            if (offer) await pc.setRemoteDescription({ type: 'offer', sdp: offer });
            const sdp = await localDescription(pc);
            if (!this.closed && this.peers.get(remote) === peer && pc.connectionState !== 'closed')
                await this.post('signal', { target_session: remote, kind: offer ? 'answer' : 'offer', sdp });
        } catch {
            if (this.closed) return;
            if (!this.peers.has(remote) && this.roster.some((person) => person.session_id === remote))
                return this.failed('Periksa konfigurasi suara dan coba lagi.');
            this.disconnect(remote);
            await this.pulse();
        } finally {
            this.negotiating.delete(remote);
        }
    }

    mute(muted: boolean) {
        for (const track of this.stream?.getAudioTracks() ?? []) track.enabled = !muted;
    }

    private leave() {
        void this.post('leave').catch(() => {});
    }

    close() {
        if (this.closed) return;
        this.closed = true;
        window.clearTimeout(this.expires);
        window.clearInterval(this.interval);
        this.stream?.getTracks().forEach((track) => track.stop());
        for (const peer of this.peers.values()) peer.pc.close();
        this.peers.clear();
        if (this.joined) this.leave();
    }
}
