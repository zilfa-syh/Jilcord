import { Head, Link, router } from '@inertiajs/react';
import {
    ChevronDown,
    Hash,
    LogOut,
    Menu,
    MessagesSquare,
    Plus,
    RefreshCcw,
    Settings2,
    Ticket,
    UserRoundPlus,
    UsersRound,
    X,
} from 'lucide-react';
import { useState, useEffect } from 'react';
import MediaDock from '../components/MediaDock';
import SidebarSearch from '../components/SidebarSearch';
import UserDock from '../components/UserDock';
import Brand from '../components/Brand';
import Avatar from '../components/chat/Avatar';
import Conversation from '../components/chat/Conversation';
import Dialog, { MemberList, type Panel } from '../components/chat/Dialog';
import type { WorkspaceProps } from '../components/chat/shared';
import { useVoiceRoom } from '../components/chat/useVoiceRoom';
import { useVoice } from '../components/social/useVoice';
import { useRealtime } from '../useRealtime';
import NightLake from '../components/NightLake';

export default function Workspace(workspace: WorkspaceProps) {
    const {
        community,
        channels,
        channel,
        members,
        auth: { user },
    } = workspace;
    const [inMediaRoom, setInMediaRoom] = useState(false);
    const voice = useVoice({ user, inMediaRoom });
    const voiceRoom = useVoiceRoom(user.id, workspace.media_enabled ? undefined : channel?.id, {
        disabled: voice.calling,
        onSessionChange: setInMediaRoom,
    });
    const [channelSearch, setChannelSearch] = useState({ community: community?.id, query: '' });
    const query = channelSearch.community === community?.id ? channelSearch.query : '';
    const matchingChannels = channels.filter((item) =>
        item.name.toLocaleLowerCase('id').includes(query.trim().replace(/^#/, '').toLocaleLowerCase('id')),
    );
    const [panel, open] = useState<Panel | null>(null);
    const [invite, setInvite] = useState('');
    useEffect(() => {
        const token = sessionStorage.getItem('jilcord.invite');
        if (token) {
            sessionStorage.removeItem('jilcord.invite');
            setInvite(token);
            open('join');
        }
    }, []);
    const [menu, showMenu] = useState(false);
    const [showMembers, toggleMembers] = useState(true);
    const { status, online, typing, whisper } = useRealtime(community?.id, community?.access_epoch, channel?.id);
    const manage = !!community && community.role !== 'member';
    return (
        <main className="flex h-dvh flex-col overflow-hidden">
            <Head title={(channel ? '#' + channel.name : 'Komunitas') + ' · Jilcord'} />
            <header className="flex min-h-16 items-center gap-4 border-b border-line px-4 md:px-6">
                <Link href="/app" className="hidden md:inline-flex">
                    <Brand />
                </Link>
                {community ? (
                    <button
                        className="flex min-w-0 items-center gap-3 rounded-xl bg-raised px-4 py-2.5 font-bold hover:bg-line md:ml-12"
                        onClick={() => open('switch')}
                    >
                        <span className="max-w-60 truncate">{community.name}</span>
                        <ChevronDown size={16} className="shrink-0 text-mint" />
                    </button>
                ) : (
                    <div className="md:hidden">
                        <Brand />
                    </div>
                )}
                <div className="ml-auto flex shrink-0 items-center gap-1 md:gap-2">
                    <Link
                        href="/social"
                        className="relative flex items-center gap-2 rounded-xl px-2.5 py-2 font-semibold text-mint hover:bg-raised"
                        title="Teman dan pesan"
                        aria-label="Teman dan pesan"
                    >
                        <MessagesSquare size={19} />
                        <span className="hidden lg:inline">Teman dan pesan</span>
                        {workspace.unread_social > 0 && (
                            <span className="absolute -top-1 -right-1 rounded-full bg-coral px-1.5 py-0.5 text-xs font-bold text-ink lg:static">
                                {workspace.unread_social > 99 ? '99+' : workspace.unread_social}
                            </span>
                        )}
                    </Link>
                    {community && (
                        <button
                            className="icon hidden sm:inline-grid"
                            aria-label="Muat ulang"
                            title="Muat ulang"
                            onClick={() => router.reload()}
                        >
                            <RefreshCcw size={16} />
                        </button>
                    )}
                    {(!community || !channel) && (
                        <Link
                            href="/profile"
                            aria-label="Profil saya"
                            className="flex items-center gap-3 rounded-lg px-2 py-1.5 hover:bg-raised"
                        >
                            <Avatar person={user} />
                            <span className="hidden max-w-40 truncate font-bold md:inline">{user.name}</span>
                        </Link>
                    )}
                    <Link href="/logout" method="post" as="button" className="icon" aria-label="Keluar" title="Keluar">
                        <LogOut size={17} />
                    </Link>
                </div>
            </header>
            {voice.controls && (
                <div className="border-b border-line px-3 py-2 md:px-6">
                    <div className="ml-auto max-w-xl">{voice.controls}</div>
                </div>
            )}
            {!community || !channel ? (
                <section className="grid flex-1 place-items-center overflow-auto px-5 py-10">
                    <div className="w-full max-w-[520px] text-center">
                        <div className="relative mx-auto mb-7 aspect-[1.4] w-full max-w-[340px] overflow-hidden rounded-3xl">
                            <NightLake />
                        </div>
                        <h1 className="text-3xl font-extrabold tracking-tight">Selamat datang di Jilcord!</h1>
                        <p className="hint mx-auto mt-3 max-w-sm">
                            Mulai ruang obrolanmu sendiri atau gunakan kode undangan dari teman.
                        </p>
                        <div className="mt-7 flex flex-wrap justify-center gap-3">
                            <button className="primary" onClick={() => open('create')}>
                                <Plus size={17} />
                                Buat komunitas
                            </button>
                            <button className="secondary" onClick={() => open('join')}>
                                <Ticket size={17} />
                                Gabung komunitas
                            </button>
                        </div>
                        {voice.notificationSettings && (
                            <div className="mt-4 inline-flex">{voice.notificationSettings}</div>
                        )}
                    </div>
                </section>
            ) : (
                <div className="flex min-h-0 flex-1 flex-col md:flex-row">
                    <aside className="contents md:flex md:w-64 md:shrink-0 md:flex-col md:border-r md:border-line md:bg-panel">
                        <div className={`min-h-0 flex-1 flex-col bg-panel md:flex ${menu ? 'flex' : 'hidden'}`}>
                            <div className="flex min-h-16 items-center justify-between border-b border-line px-4">
                                <h2 className="truncate font-bold">{community.name}</h2>
                                <button
                                    aria-label="Pengaturan komunitas"
                                    className="icon"
                                    onClick={() => open('settings')}
                                >
                                    <Settings2 size={18} />
                                </button>
                                <button
                                    className="icon md:hidden"
                                    aria-label="Tutup menu"
                                    onClick={() => showMenu(false)}
                                >
                                    <X size={19} />
                                </button>
                            </div>
                            <nav className="min-h-0 flex-1 overflow-y-auto p-3" aria-label="Kanal">
                                {manage && (
                                    <button className="menu-row mb-3 text-mint" onClick={() => open('invite')}>
                                        <UserRoundPlus size={17} />
                                        Undang teman
                                    </button>
                                )}
                                <div className="mb-2 flex h-9 items-center justify-between px-2">
                                    <h2 className="eyebrow">Kanal teks</h2>
                                    {manage && (
                                        <button
                                            aria-label="Buat kanal"
                                            className="icon"
                                            onClick={() => open('channel')}
                                        >
                                            <Plus size={18} />
                                        </button>
                                    )}
                                </div>
                                {channels.length > 0 && (
                                    <SidebarSearch
                                        label="Cari kanal"
                                        value={query}
                                        change={(value) => setChannelSearch({ community: community.id, query: value })}
                                    />
                                )}
                                {channels.length > 0 && matchingChannels.length === 0 && (
                                    <p role="status" className="px-2 py-4 text-sm text-muted">
                                        Kanal tidak ditemukan.
                                    </p>
                                )}
                                {matchingChannels.map((c) => (
                                    <Link
                                        key={c.id}
                                        href={'/channels/' + c.id}
                                        aria-current={c.id === channel.id ? 'page' : undefined}
                                        className={
                                            'menu-row mb-1 ' +
                                            (c.id === channel.id
                                                ? 'bg-mint/10 font-bold text-mint'
                                                : c.unread
                                                  ? 'font-extrabold'
                                                  : 'text-muted')
                                        }
                                    >
                                        <Hash size={18} className="shrink-0" />
                                        <span className="truncate">{c.name}</span>
                                        {c.unread && c.id !== channel.id && (
                                            <span
                                                role="img"
                                                aria-label="Belum dibaca"
                                                className="ml-auto size-2 shrink-0 rounded-full bg-coral"
                                            />
                                        )}
                                    </Link>
                                ))}
                            </nav>
                        </div>
                        <UserDock user={user} status={status}>
                            {voice.notificationSettings}
                            {workspace.media_enabled ? (
                                <MediaDock
                                    key={user.id + ':' + channel.id}
                                    endpoint={'/channels/' + channel.id + '/media'}
                                    label={'#' + channel.name}
                                    capacity={4}
                                    disabled={voice.calling}
                                    onSessionChange={setInMediaRoom}
                                />
                            ) : (
                                voiceRoom
                            )}
                        </UserDock>
                    </aside>
                    <section className={`min-h-0 min-w-0 flex-1 flex-col md:flex ${menu ? 'hidden' : 'flex'}`}>
                        <div className="flex min-h-16 items-center gap-2 border-b border-line px-3 md:px-6">
                            <button className="icon md:hidden" aria-label="Menu kanal" onClick={() => showMenu(true)}>
                                <Menu size={19} />
                            </button>
                            <Hash size={19} className="shrink-0 text-muted" />
                            <h1 className="min-w-0 truncate text-base font-extrabold">{channel.name}</h1>
                            <div className="ml-auto flex shrink-0 items-center">
                                {manage && (
                                    <button aria-label="Pengaturan kanal" className="icon" onClick={() => open('edit')}>
                                        <Settings2 size={18} />
                                    </button>
                                )}
                                <button
                                    aria-label="Anggota"
                                    aria-pressed={showMembers}
                                    className={'icon hidden xl:inline-grid ' + (showMembers ? 'text-mint' : '')}
                                    onClick={() => toggleMembers(!showMembers)}
                                >
                                    <UsersRound size={18} />
                                </button>
                                <button aria-label="Anggota" className="icon xl:hidden" onClick={() => open('members')}>
                                    <UsersRound size={18} />
                                </button>
                            </div>
                        </div>
                        <Conversation
                            key={channel.id}
                            channel={channel}
                            user={user}
                            messages={workspace.messages}
                            hasMore={workspace.has_more}
                            canRemove={(authorId) =>
                                community.role === 'owner' ||
                                (community.role === 'admin' &&
                                    members.some((member) => member.id === authorId && member.role === 'member'))
                            }
                            pins={workspace.pins ?? []}
                            canPin={manage}
                            typing={typing}
                            whisper={whisper}
                        />
                    </section>
                    {showMembers && (
                        <aside className="hidden w-64 shrink-0 overflow-y-auto border-l border-line bg-panel p-3 xl:block">
                            <h2 className="eyebrow px-3 py-4">Anggota · {members.length}</h2>
                            <MemberList workspace={workspace} open={open} online={online} />
                        </aside>
                    )}
                </div>
            )}
            {panel && (
                <Dialog
                    key={typeof panel === 'string' ? panel : panel.id}
                    panel={panel}
                    invite={invite}
                    open={(next) => {
                        setInvite('');
                        open(next);
                    }}
                    online={online}
                    workspace={workspace}
                />
            )}
        </main>
    );
}
