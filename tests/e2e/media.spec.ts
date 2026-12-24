import { expect, test, type Page } from '@playwright/test';
import { post, register } from './browser';

declare global {
    interface Window {
        mediaTracks: MediaStreamTrack[];
        mediaPeers: RTCPeerConnection[];
    }
}

test.skip(process.env.JILCORD_MEDIA_E2E !== '1', 'Requires isolated Jilcord and LiveKit servers');
test.use({ launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] } });

test('Channel media publishes audio and video and closes on membership removal', async ({ browser }) => {
    test.setTimeout(60000);
    const owner = await browser.newPage({ permissions: ['microphone', 'camera'] });
    const member = await browser.newPage({
        permissions: ['microphone', 'camera'],
        viewport: { width: 390, height: 844 },
    });
    try {
        await Promise.all([observeMedia(owner), observeMedia(member)]);
        await register(owner, 'Arum');
        const workspace = await post(owner, '/communities', { name: 'Studio media' });
        const community = new URL(workspace.url).pathname;
        const invite = await post(owner, community + '/invites', {});
        const handle = await register(member, 'Bagas');
        await post(member, '/join', { token: invite.data.token });
        await Promise.all([owner.goto(workspace.url), member.goto(workspace.url)]);
        const { props } = JSON.parse((await owner.locator('script[data-page]').textContent()) ?? '{}');
        expect(props.media_enabled).toBe(true);
        const memberID = props.members.find((person: { username: string }) => person.username === handle).id;

        for (const page of [owner, member]) {
            expect(await page.evaluate(() => window.mediaTracks.length)).toBe(0);
            await page.getByRole('button', { name: 'Gabung ruang suara' }).click();
            await expect(page.getByRole('button', { name: 'Keluar ruang suara' })).toBeVisible();
        }
        for (const page of [owner, member]) {
            const roster = page.getByRole('list', { name: 'Peserta ruang suara' });
            await expect(roster.getByRole('listitem')).toHaveCount(2);
            await expect(roster).toContainText('Arum');
            await expect(roster).toContainText('Bagas');
        }
        await Promise.all([expectRemoteAudio(owner), expectRemoteAudio(member)]);

        await member.getByRole('button', { name: 'Bisukan mikrofon' }).click();
        await expect(member.getByRole('button', { name: 'Aktifkan mikrofon' })).toBeVisible();
        await member.getByRole('button', { name: 'Aktifkan mikrofon' }).click();
        await expect(member.getByRole('button', { name: 'Bisukan mikrofon' })).toBeVisible();

        await owner.getByRole('button', { name: 'Nyalakan kamera' }).click();
        const camera = member.getByLabel('Kamera Arum', { exact: true });
        await expect(camera).toBeVisible();
        await expect.poll(() => camera.evaluate((el: HTMLVideoElement) => el.videoWidth)).toBeGreaterThan(0);
        await owner.getByRole('button', { name: 'Matikan kamera' }).click();
        await expect(camera).toHaveCount(0);
        await expectMediaStopped(owner, 'video');

        await owner.getByRole('button', { name: 'Bagikan layar' }).click();
        const screen = member.getByLabel('Layar Arum', { exact: true });
        await expect(screen).toBeVisible();
        await expect.poll(() => screen.evaluate((el: HTMLVideoElement) => el.videoWidth)).toBeGreaterThan(0);
        await owner.getByRole('button', { name: 'Hentikan berbagi layar' }).click();
        await expect(screen).toHaveCount(0);
        await expectMediaStopped(owner, 'video');

        await owner.getByRole('button', { name: 'Keluar ruang suara' }).click();
        await expectMediaStopped(owner, 'audio');
        await expect(member.getByRole('list', { name: 'Peserta ruang suara' }).getByRole('listitem')).toHaveCount(1);
        await owner.getByRole('button', { name: 'Gabung ruang suara' }).click();
        await expect(member.getByRole('list', { name: 'Peserta ruang suara' }).getByRole('listitem')).toHaveCount(2);

        const status = await owner.evaluate(
            async (path) => (await fetch(path, { method: 'DELETE' })).status,
            community + '/members/' + memberID,
        );
        expect(status).toBeLessThan(300);
        await expectMediaStopped(owner, 'audio');
        await expectMediaStopped(member, 'audio');
        await expect(owner.getByRole('button', { name: 'Gabung ruang suara' })).toBeVisible();
    } finally {
        await Promise.all([owner.close(), member.close()]);
    }
});

test('Private group members can join media and blocking closes the room', async ({ browser }) => {
    test.setTimeout(60000);
    const creator = await browser.newPage({ permissions: ['microphone'] });
    const first = await browser.newPage({ permissions: ['microphone'] });
    const second = await browser.newPage({ permissions: ['microphone'] });
    const participants = [creator, first, second];
    try {
        await Promise.all(participants.map(observeMedia));
        await register(creator, 'Citra');
        const creatorID = await currentUserID(creator);
        const members: string[] = [];
        for (const [page, name] of [
            [first, 'Dimas'],
            [second, 'Elin'],
        ] as const) {
            const handle = await register(page, name);
            members.push(await currentUserID(page));
            await post(creator, '/friends', { username: handle });
            const status = await page.evaluate(
                async (id) => (await fetch('/friends/' + id, { method: 'PATCH' })).status,
                creatorID,
            );
            expect(status).toBeLessThan(300);
        }
        const group = await post(creator, '/conversations', { name: 'Teman Studio', members });
        expect(group.url).toMatch(/\/social\/\d+$/);
        await Promise.all(participants.map((page) => page.goto(group.url)));
        for (const page of participants) {
            await page.getByRole('button', { name: 'Gabung ruang suara' }).click();
            await expect(page.getByRole('button', { name: 'Keluar ruang suara' })).toBeVisible();
        }
        for (const page of participants) {
            const roster = page.getByRole('list', { name: 'Peserta ruang suara' });
            await expect(roster.getByRole('listitem')).toHaveCount(3);
            for (const name of ['Citra', 'Dimas', 'Elin']) await expect(roster).toContainText(name);
            await expect
                .poll(() =>
                    page.evaluate(() => window.mediaTracks.some((t) => t.kind === 'audio' && t.readyState === 'live')),
                )
                .toBe(true);
        }
        await post(first, '/blocks/' + creatorID, {});
        await Promise.all(participants.map((page) => expectMediaStopped(page, 'audio')));
        await expect(second.getByRole('button', { name: 'Gabung ruang suara' })).toBeVisible();
    } finally {
        await Promise.all(participants.map((page) => page.close()));
    }
});

async function currentUserID(page: Page) {
    await page.reload();
    const { props } = JSON.parse((await page.locator('script[data-page]').textContent()) ?? '{}');
    return String(props.auth.user.id);
}

async function observeMedia(page: Page) {
    await page.addInitScript(() => {
        window.mediaTracks = [];
        window.mediaPeers = [];
        const capture = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
        navigator.mediaDevices.getUserMedia = async (constraints) => {
            const stream = await capture(constraints);
            window.mediaTracks.push(...stream.getTracks());
            return stream;
        };
        navigator.mediaDevices.getDisplayMedia = () => navigator.mediaDevices.getUserMedia({ video: true });
        window.RTCPeerConnection = new Proxy(window.RTCPeerConnection, {
            construct(target, args) {
                const peer = new target(...args);
                window.mediaPeers.push(peer);
                return peer;
            },
        });
    });
}

async function expectRemoteAudio(page: Page) {
    await expect(page.locator('audio')).toHaveJSProperty('paused', false, { timeout: 10000 });
    await expect
        .poll(() =>
            page.evaluate(async () => {
                const peers = window.mediaPeers.filter((peer) => peer.connectionState === 'connected');
                const reports = await Promise.all(peers.map((peer) => peer.getStats()));
                return reports.some((report) =>
                    [...report.values()].some(
                        (entry) => entry.type === 'inbound-rtp' && entry.kind === 'audio' && entry.totalAudioEnergy > 0,
                    ),
                );
            }),
        )
        .toBe(true);
}

async function expectMediaStopped(page: Page, kind: string) {
    await expect
        .poll(() =>
            page.evaluate((mediaKind) => {
                const tracks = window.mediaTracks.filter((track) => track.kind === mediaKind);
                return tracks.length > 0 && tracks.every((track) => track.readyState === 'ended');
            }, kind),
        )
        .toBe(true);
}
