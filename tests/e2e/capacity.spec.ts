/// <reference types="node" />
import { expect, test } from '@playwright/test';
import { randomUUID } from 'node:crypto';

test.skip(process.env.JILCORD_ROOM_CAPACITY !== '1', 'Run separately on a disposable local PostgreSQL server');

test('Only four simultaneous joins succeed in an empty channel', async ({ playwright }) => {
    const baseURL = process.env.JILCORD_E2E_ORIGIN ?? 'http://127.0.0.1:8000';
    const clients = await Promise.all(
        Array.from({ length: 5 }, () =>
            playwright.request.newContext({
                baseURL,
                extraHTTPHeaders: { 'Sec-Fetch-Site': 'same-origin', Accept: 'application/json' },
            }),
        ),
    );
    try {
        for (const client of clients) {
            const username = 'room' + randomUUID().slice(0, 8);
            const password = randomUUID();
            const response = await client.post('/register', {
                data: {
                    name: username,
                    username,
                    email: username + '@example.test',
                    password,
                    password_confirmation: password,
                },
            });
            expect(response.url()).toBe(baseURL + '/app');
        }
        const owner = clients[0];
        const community = await owner.post('/communities', {
            data: { name: 'Studio' },
        });
        expect(community.status()).toBe(200);
        const page = (await community.text()).match(/<script[^>]*data-page[^>]*>([\s\S]*?)<\/script>/);
        expect(page).toBeTruthy();
        const { props } = JSON.parse(page![1]);
        const invite = await owner.post('/communities/' + props.community.id + '/invites');
        const { token } = await invite.json();
        for (const member of clients.slice(1)) {
            expect((await member.post('/join', { data: { token } })).ok()).toBeTruthy();
        }
        const path = '/channels/' + props.channel.id + '/voice/';
        const sessions = clients.map(() => ({ session_id: randomUUID() }));
        const results = await Promise.all(
            clients.map((client, i) => client.post(path + 'join', { data: sessions[i] })),
        );
        const statuses = results.map((r) => r.status());
        expect([...statuses].sort((a, b) => a - b)).toEqual([200, 200, 200, 200, 409]);
        const winner = statuses.indexOf(200);
        const waiting = statuses.indexOf(409);
        expect((await clients[winner].post(path + 'leave', { data: sessions[winner] })).status()).toBe(204);
        const retry = await clients[waiting].post(path + 'join', { data: sessions[waiting] });
        expect(retry.status()).toBe(200);
        expect((await retry.json()).participants).toHaveLength(4);
    } finally {
        await Promise.all(clients.map((client) => client.dispose()));
    }
});
