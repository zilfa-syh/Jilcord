import { expect, type Page } from '@playwright/test';
import { randomUUID } from 'node:crypto';

export const origin = process.env.JILCORD_E2E_ORIGIN ?? 'http://127.0.0.1:8000';

export async function register(page: Page, name: string) {
    await page.goto(origin + '/register');
    const handle = name.toLowerCase() + randomUUID().slice(0, 8);
    const password = randomUUID();
    for (const [field, value] of Object.entries({
        name,
        username: handle,
        email: handle + '@example.test',
        password,
        password_confirmation: password,
    })) {
        await page.locator(`input[name="${field}"]`).fill(value);
    }
    await page.locator('form button[type=submit]').click();
    await expect(page).toHaveURL(origin + '/app');
    return handle;
}

export async function post(page: Page, path: string, data: Record<string, string | string[]>) {
    const response = await page.evaluate(
        async ({ path, data }) => {
            const res = await fetch(path, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
                body: JSON.stringify(data),
            });
            return {
                status: res.status,
                url: res.url,
                data: res.headers.get('content-type')?.includes('application/json') ? await res.json() : null,
            };
        },
        { path, data },
    );
    expect(response.status).toBeLessThan(300);
    return response;
}
