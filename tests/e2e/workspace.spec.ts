/// <reference types="node" />
import { expect, test } from '@playwright/test';
import { post, register } from './browser';

test.skip(process.env.JILCORD_E2E !== '1', 'Requires a disposable local database');

test('Community navigation preserves keyboard focus on desktop and mobile', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await register(page, 'Sari');
    const first = await post(page, '/communities', { name: 'Klub Jelajah' });
    await page.goto(first.url);

    const rail = page.getByRole('navigation', { name: 'Daftar komunitas' });
    const create = rail.getByRole('button', { name: 'Buat komunitas' });
    await create.focus();
    await page.keyboard.press('Enter');
    const dialog = page.getByRole('dialog', { name: 'Buat komunitas' });
    await expect(dialog).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(create).toBeFocused();

    await create.click();
    await dialog.getByRole('textbox', { name: 'Nama komunitas' }).fill('Ruang Pagi');
    await dialog.getByRole('button', { name: 'Buat komunitas' }).click();
    await expect(rail.getByRole('link', { name: 'Ruang Pagi' })).toHaveAttribute('aria-current', 'true');
    const original = rail.getByRole('link', { name: 'Klub Jelajah' });
    await original.click();
    await expect(original).toHaveAttribute('aria-current', 'true');

    await page.setViewportSize({ width: 390, height: 844 });
    await expect(rail).toBeHidden();
    const composer = page.getByRole('textbox', { name: 'Tulis pesan' });
    await composer.fill('Rute untuk besok');
    const menu = page.getByRole('button', { name: 'Menu kanal' });
    await menu.click();
    const close = page.getByRole('button', { name: 'Tutup menu' });
    await expect(close).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(menu).toBeFocused();
    await menu.click();
    await page.getByRole('link', { name: 'Langsung ke percakapan' }).focus();
    await page.keyboard.press('Enter');
    await expect(page.locator('#percakapan')).toBeFocused();
    await expect(composer).toHaveValue('Rute untuk besok');
});
