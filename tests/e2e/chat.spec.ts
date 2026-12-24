/// <reference types="node" />
import { expect, test } from '@playwright/test';
import { randomUUID } from 'node:crypto';
import { observeVoice, verifyRoom, verifyVoice } from './voice';

import { origin, post, register } from './browser';

test.skip(process.env.JILCORD_E2E !== '1', 'Requires a disposable local database and running Reverb worker');
test.use({ launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] } });

test('Two sessions synchronize messages and respect removal', async ({ browser }) => {
    test.setTimeout(60000);
    const owner = await browser.newPage({ permissions: ['microphone'] });
    const member = await browser.newPage({ viewport: { width: 390, height: 844 }, permissions: ['microphone'] });
    const relayOnly = process.env.JILCORD_TEST_FORCE_RELAY === '1';
    await Promise.all([observeVoice(owner, relayOnly), observeVoice(member, relayOnly)]);
    const ownerHandle = await register(owner, 'Raka');
    const workspace = await post(owner, '/communities', { name: 'Senja' });
    const group = new URL(workspace.url).pathname;
    const invite = await post(owner, group + '/invites', {});
    await member.goto(origin + '/login#invite=' + invite.data.token);
    await expect(member).toHaveURL(origin + '/login');
    const memberHandle = await register(member, 'Nara');
    await expect(member.locator('input[name=token]')).toHaveValue(invite.data.token);
    await member.getByRole('button', { name: 'Gabung', exact: true }).click();
    await expect(member).toHaveURL(workspace.url);
    await owner.goto(workspace.url);
    const { props } = JSON.parse((await owner.locator('script[data-page]').textContent()) ?? '{}');
    const channel = '/channels/' + props.channel.id;
    const memberId = props.members.find((u: { name: string }) => u.name === 'Nara').id;
    const subscribed = member.waitForResponse((r) => r.url().endsWith('/broadcasting/auth') && r.status() === 200, {
        timeout: 8000,
    });
    await Promise.all([owner.goto(origin + channel), member.goto(origin + channel)]);
    await subscribed;
    const composer = owner.locator('textarea').last();
    await expect(composer).toBeVisible();
    await expect(member.locator('textarea').last()).toBeVisible();
    await test.step('Filter channels without changing the open channel', async () => {
        const search = owner.getByRole('textbox', { name: 'Cari kanal' });
        const active = owner.locator(`a[href="${channel}"][aria-current="page"]`);
        await search.fill('kanal-yang-tidak-ada');
        await expect(owner.getByText('Kanal tidak ditemukan.', { exact: true })).toBeVisible();
        await expect(active).toHaveCount(0);
        await expect(owner).toHaveURL(origin + channel);
        await expect(composer).toBeVisible();
        await search.press('Escape');
        await expect(search).toHaveValue('');
        await search.fill(String(props.channel.name).toUpperCase());
        await expect(active).toBeVisible();
        await owner.getByRole('button', { name: 'Hapus pencarian kanal' }).click();
        await expect(search).toHaveValue('');
        await expect(active).toBeVisible();
    });
    const payload = { client_id: randomUUID(), body: 'Satu pesan untuk beberapa percobaan' };
    const retries = await Promise.all(Array.from({ length: 4 }, () => post(owner, channel + '/messages', payload)));
    expect(new Set(retries.map((r) => r.data.message.id)).size).toBe(1);
    await expect(member.getByText(payload.body, { exact: true })).toBeVisible({ timeout: 10000 });
    const message = 'Sampai jumpa di Senja!';
    await composer.fill(message);
    await expect(member.getByText(/sedang mengetik/)).toBeVisible();
    await composer.press('Enter');
    await expect(member.getByText(message, { exact: true })).toBeVisible({ timeout: 10000 });
    await expect(owner.getByText(message, { exact: true })).toHaveCount(1);
    expect(await member.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBeTruthy();
    const original = member.getByRole('article').filter({ hasText: message });
    await original.getByRole('button', { name: 'Tambah reaksi' }).click();
    await original.getByRole('button', { name: '🔥' }).click();
    await expect(owner.getByRole('button', { name: '🔥 1' })).toBeVisible({ timeout: 10000 });
    await owner
        .getByRole('article')
        .filter({ hasText: message })
        .getByRole('button', { name: 'Sematkan pesan' })
        .click();
    await expect(member.getByText(/1 pesan disematkan/)).toBeVisible({ timeout: 10000 });
    await original.getByRole('button', { name: 'Balas pesan' }).click();
    await member.getByLabel('Tulis pesan').fill('Siap!');
    await member.getByLabel('Tulis pesan').press('Enter');
    await expect(owner.getByRole('article').filter({ hasText: 'Siap!' }).locator('blockquote')).toContainText(message, {
        timeout: 10000,
    });
    await test.step('Join the channel voice room, mute and leave', () =>
        verifyRoom(owner, member, ownerHandle, memberHandle, relayOnly));
    const result = await owner.evaluate(
        async (path) => (await fetch(path, { method: 'DELETE' })).status,
        group + '/members/' + memberId,
    );
    expect(result).toBeLessThan(300);
    const denied = await member.request.get(origin + channel + '/messages', {
        headers: { Accept: 'application/json' },
    });
    expect([403, 404]).toContain(denied.status());
    await post(owner, channel + '/messages', { client_id: randomUUID(), body: 'Setelah keluar' });
    await expect(member.locator('textarea')).toHaveCount(0, { timeout: 10000 });
    await expect.poll(() => member.evaluate(() => window.mic?.readyState), { timeout: 10000 }).toBe('ended');
    await expect(member.getByText('Setelah keluar')).toHaveCount(0);
    await owner.close();
    await member.close();
});

test('A removed message cannot persist in previously loaded history', async ({ page }) => {
    await register(page, 'Dita');
    const workspace = await post(page, '/communities', { name: 'Lentera' });
    await page.goto(workspace.url);
    const { props } = JSON.parse((await page.locator('script[data-page]').textContent()) ?? '{}');
    const channel = '/channels/' + props.channel.id;
    const first = await post(page, channel + '/messages', { client_id: randomUUID(), body: 'Pesan pertama' });
    for (let i = 1; i <= 50; i++) {
        await post(page, channel + '/messages', { client_id: randomUUID(), body: 'Pesan berikutnya ' + i });
    }
    await page.goto(origin + channel);
    const earlier = page.getByRole('button', { name: 'Muat pesan sebelumnya' });
    await earlier.click();
    await expect(page.getByText('Pesan pertama', { exact: true })).toBeVisible();
    const result = await page.evaluate(
        async (id) =>
            (await fetch('/messages/' + id, { method: 'DELETE', headers: { Accept: 'application/json' } })).status,
        first.data.message.id,
    );
    expect(result).toBe(200);
    await expect(page.getByText(/Riwayat berubah/)).toBeVisible({ timeout: 10000 });
    await earlier.click();
    await expect(earlier).toHaveCount(0);
    await expect(page.getByText('Pesan pertama', { exact: true })).toHaveCount(0);
});

test('Friends can start a private conversation and stop new messages by blocking', async ({ browser }) => {
    test.setTimeout(60000);
    const sender = await browser.newPage({ permissions: ['microphone'] });
    const recipientContext = await browser.newContext({
        viewport: { width: 390, height: 844 },
        permissions: ['microphone'],
    });
    const recipient = await recipientContext.newPage();
    const relayOnly = process.env.JILCORD_TEST_FORCE_RELAY === '1';
    await Promise.all([observeVoice(sender, relayOnly), observeVoice(recipient, relayOnly)]);
    const senderName = await register(sender, 'Dara');
    const recipientName = await register(recipient, 'Bayu');
    await Promise.all(
        [sender, recipient].map(async (page) => {
            await page
                .getByRole('link', { name: /Teman dan pesan/ })
                .first()
                .click();
            await expect(page).toHaveURL(origin + '/social');
        }),
    );
    await sender.locator('input[name=username]').fill(recipientName);
    await sender.getByRole('button', { name: 'Kirim permintaan' }).click();
    await recipient.getByRole('button', { name: 'Notifikasi, 1 belum dibaca' }).click({ timeout: 10000 });
    await expect(recipient.getByRole('dialog')).toContainText('mengirim permintaan pertemanan');
    await recipient.getByRole('button', { name: 'Tandai semua dibaca' }).click();
    await expect(recipient.getByRole('dialog').getByRole('status')).toHaveText('0 notifikasi belum dibaca');
    await recipient.getByRole('button', { name: 'Tutup' }).click();
    await expect(recipient.getByRole('button', { name: 'Notifikasi, 0 belum dibaca' })).toBeVisible();
    await recipient.getByRole('button', { name: 'Terima', exact: true }).click({ timeout: 10000 });
    await sender.getByLabel('Kirim pesan ke @' + recipientName).click({ timeout: 10000 });
    await expect(sender).toHaveURL(/\/social\/\d+$/);
    const thread = sender.url();
    await recipient.goto(thread);
    const compose = sender.getByLabel('Tulis pesan pribadi');
    await compose.fill('Hanya untuk Bayu');
    await compose.press('Enter');
    await expect(recipient.getByText('Hanya untuk Bayu', { exact: true })).toBeVisible({ timeout: 10000 });
    await test.step('Find an active conversation by username and clear the search', async () => {
        const search = sender.getByRole('textbox', { name: 'Cari percakapan' });
        const active = sender.locator(`a[href="${new URL(thread).pathname}"][aria-current="page"]`);
        await search.fill('percakapan-yang-tidak-ada');
        await expect(sender.getByText('Percakapan tidak ditemukan.', { exact: true })).toBeVisible();
        await expect(sender).toHaveURL(thread);
        await expect(compose).toBeVisible();
        await search.fill('@' + recipientName.toUpperCase());
        await expect(active).toBeVisible();
        await sender.getByRole('button', { name: 'Hapus pencarian percakapan' }).click();
        await expect(search).toHaveValue('');
        await expect(active).toBeVisible();
    });
    await test.step('Call, mute and hang up in a DM', () => verifyVoice(sender, recipient, { relayOnly }));
    await test.step('Recover a missed invite in the workspace and exchange audio', async () => {
        await recipient.goto('about:blank');
        const invited = sender.waitForResponse(
            (response) => response.url().endsWith('/voice') && response.request().postDataJSON()?.kind === 'invite',
        );
        await verifyVoice(sender, recipient, {
            relayOnly,
            onInvite: async () => {
                expect((await invited).status()).toBe(204);
                const recovered = recipient.waitForResponse(
                    (response) => response.url().endsWith('/voice/incoming') && response.ok(),
                );
                await recipient.goto(origin + '/app');
                const invites = await (await recovered).json();
                expect(invites).toEqual([
                    expect.objectContaining({ sender: expect.objectContaining({ name: 'Dara' }) }),
                ]);
                await expect(recipient.getByText('@' + senderName, { exact: true })).toBeVisible();
            },
        });
        await recipient.goto(thread);
    });
    await test.step('A denied microphone ends the call and shows recovery guidance', async () => {
        await recipient.evaluate(() => {
            const capture = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
            navigator.mediaDevices.getUserMedia = async () => {
                navigator.mediaDevices.getUserMedia = capture;
                throw new DOMException('Microphone permission denied', 'NotAllowedError');
            };
        });
        await sender.getByRole('button', { name: 'Mulai panggilan suara' }).click();
        await recipient.getByRole('button', { name: 'Terima panggilan' }).click();
        await expect(recipient.getByText(/Akses mikrofon ditolak/)).toBeVisible();
        await expect(sender.getByRole('button', { name: 'Akhiri panggilan' })).toHaveCount(0);
        expect(await recipient.evaluate(() => window.mic)).toBeUndefined();
    });
    expect(await recipient.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBeTruthy();
    await test.step('Read one notification and then all without losing the active chat or draft', async () => {
        // Stay above the bottom of the chat so the incoming reply is not automatically read.
        await compose.fill('Baris percakapan\n'.repeat(60));
        await compose.press('Enter');
        await expect(compose).toHaveValue('');
        await compose.fill('Draf balasan');
        await sender.getByRole('log').evaluate((el) => el.scrollTo(0, 0));
        await expect(sender.getByRole('button', { name: 'Pesan terbaru' })).toBeVisible();
        const reply = recipient.getByLabel('Tulis pesan pribadi');
        await reply.fill('Sudah kuterima!');
        await reply.press('Enter');
        await sender.getByRole('button', { name: 'Notifikasi, 2 belum dibaca' }).click({ timeout: 10000 });
        const panel = sender.getByRole('dialog');
        const unread = panel.getByRole('button', { name: /^Tandai dibaca dari Bayu/ });
        await expect(unread).toHaveCount(2);
        await unread.first().click();
        await expect(panel.getByRole('status')).toHaveText('1 notifikasi belum dibaca');
        await expect(unread).toHaveCount(1);
        await expect(sender).toHaveURL(thread);
        await panel.getByRole('button', { name: 'Tandai semua dibaca' }).click();
        await expect(panel.getByRole('status')).toHaveText('0 notifikasi belum dibaca');
        await expect(unread).toHaveCount(0);
        await panel.getByRole('button', { name: 'Tutup' }).click();
        await expect(sender).toHaveURL(thread);
        await expect(compose).toHaveValue('Draf balasan');
    });
    await test.step('Blocking ends an active Workspace call and prevents new messages', async () => {
        await recipient.goto(origin + '/app');
        await verifyVoice(sender, recipient, {
            relayOnly,
            endCall: async () => {
                const settings = await recipientContext.newPage();
                try {
                    await settings.goto(origin + '/social');
                    settings.once('dialog', (dialog) => dialog.accept());
                    await settings.getByLabel('Blokir @' + senderName, { exact: true }).click();
                    await expect(settings.getByLabel('Buka blokir @' + senderName, { exact: true })).toBeVisible();
                } finally {
                    await settings.close();
                }
            },
        });
        await recipient.goto(origin + '/social');
    });
    await expect(recipient.getByLabel('Buka blokir @' + senderName, { exact: true })).toBeVisible();
    await expect(compose).not.toBeVisible({ timeout: 10000 });
    await expect(sender.getByText('Hanya untuk Bayu', { exact: true })).toBeVisible();
    await sender.close();
    await recipientContext.close();
});
