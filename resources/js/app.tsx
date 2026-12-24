import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

if (typeof window !== 'undefined') {
    const invite = new URLSearchParams(location.hash.slice(1)).get('invite');
    if (invite && /^[A-Za-z0-9_-]{10,128}$/.test(invite)) {
        sessionStorage.setItem('jilcord.invite', invite);
        history.replaceState(history.state, '', location.pathname + location.search);
    }
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#45e0b7',
    },
});
