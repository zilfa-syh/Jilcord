import { Form, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Check, Copy, Plus, Ticket, X } from 'lucide-react';
import { Field, Submit } from '../Fields';
import Avatar from './Avatar';
import MessageSearch from './MessageSearch';
import { request, type Member, type WorkspaceProps } from './shared';

export type Panel =
    | 'switch'
    | 'create'
    | 'join'
    | 'invite'
    | 'channel'
    | 'edit'
    | 'settings'
    | 'members'
    | 'search'
    | Member;
const titles = {
    switch: 'Komunitas',
    create: 'Buat komunitas',
    join: 'Gabung komunitas',
    invite: 'Undang teman',
    channel: 'Buat kanal',
    edit: 'Pengaturan kanal',
    settings: 'Pengaturan komunitas',
    members: 'Anggota',
    search: 'Cari pesan',
};
type Props = {
    invite?: string;
    panel: Panel;
    open: (panel: Panel | null) => void;
    workspace: WorkspaceProps;
    online: Set<string>;
};

function Invite({ path }: { path: string }) {
    const [token, setToken] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [copied, setCopied] = useState('');
    async function generate() {
        setBusy(true);
        setError('');
        try {
            const result = await request<{ token: string }>(path + '/invites', 'POST', {});
            setToken(result.token);
        } catch {
            setError('Gagal membuat kode. Silakan coba lagi.');
        } finally {
            setBusy(false);
        }
    }
    async function copy(link = false) {
        try {
            await navigator.clipboard.writeText(link ? location.origin + '/login#invite=' + token : token);
            setCopied(link ? 'link' : 'code');
        } catch {
            setError('Pilih kode di atas untuk menyalinnya secara manual.');
        }
    }
    return (
        <>
            <p className="hint mb-5">Bagikan kode ini kepada temanmu. Kode berlaku 7 hari untuk 25 orang.</p>
            {token ? (
                <div className="flex gap-2">
                    <input
                        aria-label="Kode undangan"
                        className="field min-w-0"
                        value={token}
                        readOnly
                        onFocus={(e) => e.target.select()}
                    />
                    <button className="primary" onClick={() => void copy()}>
                        {copied === 'code' ? <Check size={18} /> : <Copy size={18} />}
                        {copied === 'code' ? 'Disalin' : 'Salin'}
                    </button>
                </div>
            ) : (
                <button onClick={() => void generate()} disabled={busy} className="primary w-full">
                    {busy ? 'Membuat…' : 'Buat kode undangan'}
                </button>
            )}
            {token && (
                <button className="textlink mt-4" onClick={() => void copy(true)}>
                    {copied === 'link' ? 'Tautan disalin' : 'Salin tautan undangan'}
                </button>
            )}
            {error && (
                <p className="mt-3 text-coral" role="alert">
                    {error}
                </p>
            )}
        </>
    );
}

export function MemberList({ workspace: { members, auth, community }, open, online }: Omit<Props, 'panel'>) {
    return members.map((person) => {
        const canManage =
            auth.user.id !== person.id &&
            (community?.role === 'owner' || (community?.role === 'admin' && person.role === 'member'));
        const content = (
            <>
                <span className="relative">
                    <Avatar person={person} />
                    {online.has(person.id) && (
                        <span
                            aria-label="Online"
                            className="absolute right-0 bottom-0 size-3 rounded-full border-2 border-panel bg-mint"
                        />
                    )}
                </span>
                <span className="min-w-0">
                    <span className="block truncate font-semibold">{person.name}</span>
                    <span className="block truncate text-xs text-muted">
                        @{person.username}{' '}
                        {person.role === 'owner' ? '· Pemilik' : person.role === 'admin' ? '· Admin' : ''}
                    </span>
                </span>
            </>
        );
        return canManage ? (
            <button className="menu-row" key={person.id} onClick={() => open(person)}>
                {content}
            </button>
        ) : (
            <div className="flex items-center gap-3 px-3 py-2.5" key={person.id}>
                {content}
            </div>
        );
    });
}

export default function Dialog({ invite, panel, open, workspace, online }: Props) {
    const { auth, community, communities, channel, bans } = workspace;
    const ref = useRef<HTMLDialogElement>(null);
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);
    const title = typeof panel === 'string' ? titles[panel] : panel.name;
    const communityPath = '/communities/' + community?.id;
    const memberPath = communityPath + '/members/';
    const banPath = communityPath + '/bans/';
    const channelPath = '/channels/' + channel?.id;
    const channelForm = panel === 'edit' || panel === 'channel';
    const edit = panel === 'edit' || panel === 'settings';
    const action =
        panel === 'join'
            ? '/join'
            : panel === 'create'
              ? '/communities'
              : panel === 'settings'
                ? communityPath
                : panel === 'edit'
                  ? channelPath
                  : communityPath + '/channels';
    function close() {
        open(null);
    }
    useEffect(() => {
        const dialog = ref.current;
        const trigger = document.activeElement;
        dialog?.showModal();
        dialog?.querySelector<HTMLInputElement>('input[type="search"]')?.focus({ preventScroll: true });
        return () => {
            dialog?.close();
            if (trigger instanceof HTMLElement && trigger.isConnected) trigger.focus({ preventScroll: true });
        };
    }, []);
    function confirmAction(label: string, url: string, role?: string, method: 'delete' | 'patch' | 'post' = 'delete') {
        if (!window.confirm(label + '?')) return;
        setBusy(true);
        router.visit(url, {
            method,
            data: role ? { role } : {},
            onSuccess: close,
            onError: (errors) => setError(Object.values(errors)[0]),
            onFinish: () => setBusy(false),
        });
    }
    return (
        <dialog
            ref={ref}
            aria-labelledby="dialog-title"
            onCancel={close}
            className="m-auto w-[min(92vw,430px)] rounded-2xl border border-line bg-panel p-6 text-white shadow-2xl backdrop:bg-black/65"
        >
            <div className="mb-5 flex items-center justify-between gap-2">
                <h2 id="dialog-title" className="text-xl font-extrabold tracking-tight wrap-anywhere">
                    {title}
                </h2>
                <button className="icon" aria-label="Tutup" onClick={close}>
                    <X size={19} />
                </button>
            </div>
            {panel === 'switch' ? (
                <>
                    {communities.map((c) => (
                        <Link
                            key={c.id}
                            className={
                                'menu-row wrap-anywhere ' + (community?.id === c.id ? 'bg-raised text-mint' : '')
                            }
                            href={'/communities/' + c.id}
                        >
                            {c.name}
                        </Link>
                    ))}
                    <div className="mt-3 border-t border-line pt-3">
                        <button className="menu-row" onClick={() => open('create')}>
                            <Plus size={18} />
                            Buat komunitas
                        </button>
                        <button className="menu-row" onClick={() => open('join')}>
                            <Ticket size={18} />
                            Gabung komunitas
                        </button>
                    </div>
                </>
            ) : panel === 'search' ? (
                channel && <MessageSearch key={channel.id} channel={channel} />
            ) : panel === 'invite' ? (
                <Invite path={communityPath} />
            ) : panel === 'members' ? (
                <MemberList workspace={workspace} open={open} online={online} />
            ) : typeof panel === 'object' ? (
                <fieldset disabled={busy}>
                    <div className="mb-4 text-muted">@{panel.username}</div>
                    {community?.role === 'owner' && (
                        <>
                            <button
                                className="menu-row"
                                onClick={() =>
                                    confirmAction(
                                        'Ubah peran anggota',
                                        memberPath + panel.id,
                                        panel.role === 'admin' ? 'member' : 'admin',
                                        'patch',
                                    )
                                }
                            >
                                {panel.role === 'admin' ? 'Cabut hak admin' : 'Jadikan admin'}
                            </button>
                            <button
                                className="menu-row"
                                onClick={() =>
                                    confirmAction(
                                        'Alihkan kepemilikan komunitas ke ' + panel.name,
                                        memberPath + panel.id,
                                        'owner',
                                        'patch',
                                    )
                                }
                            >
                                Alihkan kepemilikan
                            </button>
                        </>
                    )}
                    <button
                        className="menu-row text-coral"
                        onClick={() => confirmAction('Keluarkan anggota', memberPath + panel.id)}
                    >
                        Keluarkan anggota
                    </button>
                    <button
                        className="menu-row text-coral"
                        onClick={() =>
                            confirmAction('Blokir anggota dari komunitas', banPath + panel.id, undefined, 'post')
                        }
                    >
                        Blokir dari komunitas
                    </button>
                </fieldset>
            ) : (
                <>
                    {panel === 'settings' && community?.role === 'member' ? (
                        <p className="hint wrap-anywhere">{community.description}</p>
                    ) : (
                        <Form method={edit ? 'patch' : 'post'} action={action} onSuccess={close} className="grid gap-4">
                            {panel === 'join' ? (
                                <Field
                                    defaultValue={invite}
                                    name="token"
                                    label="Kode undangan"
                                    placeholder="Tempel kode dari temanmu"
                                />
                            ) : (
                                <>
                                    <Field
                                        name="name"
                                        label={channelForm ? 'Nama kanal' : 'Nama komunitas'}
                                        maxLength={channelForm ? 64 : 80}
                                        defaultValue={
                                            panel === 'edit'
                                                ? channel?.name
                                                : panel === 'settings'
                                                  ? community?.name
                                                  : ''
                                        }
                                        placeholder={channelForm ? 'Misalnya, musik' : 'Misalnya, Klub Buku'}
                                    />
                                    {channelForm ? (
                                        <Field
                                            required={false}
                                            name="topic"
                                            label="Topik (opsional)"
                                            maxLength={500}
                                            defaultValue={edit ? channel?.topic : ''}
                                        />
                                    ) : (
                                        <Field
                                            required={false}
                                            name="description"
                                            label="Deskripsi (opsional)"
                                            maxLength={500}
                                            defaultValue={edit ? community?.description : ''}
                                        />
                                    )}
                                </>
                            )}
                            <Submit label={edit ? 'Simpan perubahan' : panel === 'join' ? 'Gabung' : title} />
                        </Form>
                    )}
                    {panel === 'edit' && workspace.channels.length > 1 && (
                        <button
                            disabled={busy}
                            className="mt-5 text-coral"
                            onClick={() => confirmAction('Hapus kanal dan semua pesannya', channelPath)}
                        >
                            Hapus kanal
                        </button>
                    )}
                    {panel === 'settings' && (
                        <>
                            {!!bans?.length && (
                                <details className="mt-5">
                                    <summary>Anggota diblokir ({bans.length})</summary>
                                    {bans.map((p) => (
                                        <button
                                            className="menu-row wrap-anywhere"
                                            disabled={busy}
                                            key={p.id}
                                            onClick={() => confirmAction('Buka blokir ' + p.name, banPath + p.id)}
                                        >
                                            Buka blokir @{p.username}
                                        </button>
                                    ))}
                                </details>
                            )}
                            {community?.role === 'owner' ? (
                                <button
                                    disabled={busy}
                                    className="mt-5 text-coral"
                                    onClick={() =>
                                        confirmAction(
                                            'Hapus komunitas dan seluruh pesannya secara permanen',
                                            communityPath,
                                        )
                                    }
                                >
                                    Hapus komunitas
                                </button>
                            ) : (
                                <button
                                    disabled={busy}
                                    className="mt-5 text-coral"
                                    onClick={() => confirmAction('Keluar dari komunitas', memberPath + auth.user.id)}
                                >
                                    Keluar dari komunitas
                                </button>
                            )}
                        </>
                    )}
                </>
            )}
            {error && (
                <p role="alert" className="mt-3 text-coral">
                    {error}
                </p>
            )}
        </dialog>
    );
}
