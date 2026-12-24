import { expect, type Page } from '@playwright/test';

declare global {
    interface Window {
        peer?: RTCPeerConnection;
        mic?: MediaStreamTrack;
    }
}

export async function observeVoice(page: Page) {
    await page.addInitScript(() => {
        const capture = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
        navigator.mediaDevices.getUserMedia = async (constraints) => {
            const stream = await capture(constraints);
            window.mic = stream.getAudioTracks()[0];
            return stream;
        };
        window.RTCPeerConnection = new Proxy(RTCPeerConnection, {
            construct(target, args) {
                window.peer = new target(...args);
                return window.peer;
            },
        });
    });
}

async function expectAudio(page: Page) {
    await expect(page.locator('audio')).toHaveJSProperty('paused', false, { timeout: 15000 });
    await expect
        .poll(() =>
            page.evaluate(async () => {
                const stats = await window.peer?.getStats();
                let received = false;
                stats?.forEach((entry) => {
                    if (entry.type === 'inbound-rtp' && entry.kind === 'audio' && entry.totalAudioEnergy > 0)
                        received = true;
                });
                return received;
            }),
        )
        .toBe(true);
}

async function verifyMute(page: Page) {
    await page.getByRole('button', { name: 'Bisukan mikrofon' }).click();
    await expect.poll(() => page.evaluate(() => window.mic?.enabled)).toBe(false);
    await page.getByRole('button', { name: 'Aktifkan mikrofon' }).click();
    await expect.poll(() => page.evaluate(() => window.mic?.enabled)).toBe(true);
}

export async function verifyRoom(owner: Page, member: Page, ownerHandle: string, memberHandle: string) {
    for (const page of [owner, member]) {
        expect(await page.evaluate(() => Boolean(window.mic))).toBe(false);
        await page.getByRole('button', { name: 'Gabung ruang suara' }).click();
        await expect(page.getByRole('button', { name: 'Keluar ruang suara' })).toBeVisible();
    }
    for (const page of [owner, member]) {
        const roster = page.getByRole('list', { name: 'Peserta ruang suara' });
        await expect(roster.getByRole('listitem')).toHaveCount(2, { timeout: 12000 });
        await expect(roster).toContainText('@' + ownerHandle);
        await expect(roster).toContainText('@' + memberHandle);
    }
    await Promise.all([expectAudio(owner), expectAudio(member)]);
    await verifyMute(member);
    await owner.getByRole('button', { name: 'Keluar ruang suara' }).click();
    await expect.poll(() => owner.evaluate(() => window.mic?.readyState)).toBe('ended');
    expect(await owner.evaluate(() => window.peer?.connectionState)).toBe('closed');
    await expect(member.getByRole('list', { name: 'Peserta ruang suara' }).getByRole('listitem')).toHaveCount(1, {
        timeout: 12000,
    });
    expect(await member.evaluate(() => window.peer?.connectionState)).toBe('closed');
    expect(await member.evaluate(() => window.mic?.readyState)).toBe('live');
}

export async function verifyVoice(caller: Page, recipient: Page) {
    await caller.getByRole('button', { name: 'Mulai panggilan suara' }).click();
    const accept = recipient.getByRole('button', { name: 'Terima panggilan' });
    await expect(accept).toBeVisible({ timeout: 10000 });
    expect(await recipient.evaluate(() => Boolean(window.mic))).toBe(false);
    await accept.click();
    for (const page of [caller, recipient]) {
        await expect(page.getByText('Terhubung', { exact: true })).toBeVisible({ timeout: 15000 });
    }
    await Promise.all([expectAudio(caller), expectAudio(recipient)]);
    await verifyMute(caller);

    await recipient.getByRole('button', { name: 'Akhiri panggilan' }).click();
    for (const page of [caller, recipient]) {
        await expect(page.getByRole('button', { name: 'Mulai panggilan suara' })).toBeEnabled({ timeout: 10000 });
        expect(await page.evaluate(() => window.mic?.readyState)).toBe('ended');
        expect(await page.evaluate(() => window.peer?.connectionState)).toBe('closed');
    }
}
