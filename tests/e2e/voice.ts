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
    await expect(page.getByText('Terhubung', { exact: true })).toBeVisible({ timeout: 15000 });
    await expect(page.locator('audio')).toHaveJSProperty('paused', false);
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

export async function verifyVoice(caller: Page, recipient: Page) {
    await caller.getByRole('button', { name: 'Mulai panggilan suara' }).click();
    const accept = recipient.getByRole('button', { name: 'Terima panggilan' });
    await expect(accept).toBeVisible({ timeout: 10000 });
    expect(await recipient.evaluate(() => Boolean(window.mic))).toBe(false);
    await accept.click();
    await Promise.all([expectAudio(caller), expectAudio(recipient)]);

    await caller.getByRole('button', { name: 'Bisukan mikrofon' }).click();
    await expect.poll(() => caller.evaluate(() => window.mic?.enabled)).toBe(false);
    await caller.getByRole('button', { name: 'Aktifkan mikrofon' }).click();
    await expect.poll(() => caller.evaluate(() => window.mic?.enabled)).toBe(true);

    await recipient.getByRole('button', { name: 'Akhiri panggilan' }).click();
    for (const page of [caller, recipient]) {
        await expect(page.getByRole('button', { name: 'Mulai panggilan suara' })).toBeEnabled({ timeout: 10000 });
        expect(await page.evaluate(() => window.mic?.readyState)).toBe('ended');
        expect(await page.evaluate(() => window.peer?.connectionState)).toBe('closed');
    }
}
