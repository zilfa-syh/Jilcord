export type RoomSignal = {
    channel_id: string;
    sender_id: string;
    session_id: string;
    target_session: string;
    kind: 'offer' | 'answer';
    sdp: string;
};

export function audioPeer() {
    const stun = import.meta.env.VITE_STUN_URL;
    return new RTCPeerConnection({ iceServers: stun ? [{ urls: stun }] : [] });
}

export async function localDescription(pc: RTCPeerConnection) {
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
    if (!pc.localDescription?.sdp) throw new Error('Deskripsi suara tidak tersedia.');
    return pc.localDescription.sdp;
}
