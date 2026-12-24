import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

const { CODESPACE_NAME, GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN } = process.env;
const forwardedHost = (port: number) => `${CODESPACE_NAME}-${port}.${GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN}`;
const viteHost = CODESPACE_NAME && GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN ? forwardedHost(5173) : undefined;

export default defineConfig(({ isSsrBuild }) => ({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'referesi-ui/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: [
            '**/*.md',
            'resources/views/**',
            'referesi-ui/**',
            'skills-lock.json',
            '.playwright/cli.config.json',
        ],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    ssr: isSsrBuild ? { noExternal: true } : undefined,
    server: {
        ...(viteHost && {
            host: '127.0.0.1',
            port: 5173,
            strictPort: true,
            allowedHosts: [viteHost],
            origin: 'https://' + viteHost,
            cors: { origin: 'https://' + forwardedHost(Number(process.env.SERVER_PORT || 8000)) },
            hmr: { host: viteHost, protocol: 'wss' as const, clientPort: 443 },
        }),
        watch: { ignored: ['**/storage/**'] },
    },
}));
