import { Head, Link, router } from '@inertiajs/react';
import {
    ChevronDown,
    Compass,
    Layers3,
    Hash,
    LogOut,
    Menu,
    MessagesSquare,
    Plus,
    RefreshCcw,
    Search,
    Settings2,
    Ticket,
    UserRoundPlus,
    UsersRound,
    X,
} from 'lucide-react';
import { useState, useEffect, useRef } from 'react';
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

const landscape = <NightLake />;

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
    const menuTrigger = useRef<HTMLButtonElement>(null);
    const menuClose = useRef<HTMLButtonElement>(null);
    function setMobileMenu(visible: boolean) {
        showMenu(visible);
        requestAnimationFrame(() => (visible ? menuClose : menuTrigger).current?.focus({ preventScroll: true }));
    }
    const [showMembers, toggleMembers] = useState(true);
    const { status, online, typing, whisper } = useRealtime(community?.id, community?.access_epoch, channel?.id);
    const manage = !!community && community.role !== 'member';
    return (
        <main className="flex h-dvh flex-col overflow-hidden">
            <Head title={(channel ? '#' + channel.name : 'Komunitas') + ' · Jilcord'} />
            {community && channel && (
                <a
                    href="#percakapan"
                    onClick={() => showMenu(false)}
                    className="sr-only focus-visible:not-sr-only focus-visible:absolute focus-visible:z-20 focus-visible:rounded-lg focus-visible:bg-ink focus-visible:p-3"
                >
                    Langsung ke percakapan
                </a>
            )}
            <header className="flex min-h-14 items-center gap-4 border-b border-line bg-ink px-3 md:px-5">
                <Link href="/app" className="hidden md:inline-flex">
                    <Brand />
                </Link>
                {community ? (
                    <button
                        className={
                            'flex min-w-0 items-center gap-2 rounded-lg px-2 py-2 font-bold hover:bg-raised ' +
                            (channel ? 'md:hidden' : '')
                        }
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
                <span className="hidden items-center gap-2 border-l border-line pl-4 text-sm font-semibold text-muted md:inline-flex">
                    <Layers3 size={16} aria-hidden />
                    Komunitas
                </span>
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
                    <div className="grid w-full max-w-4xl overflow-hidden rounded-3xl border border-line bg-panel shadow-2xl shadow-black/20 sm:grid-cols-[0.9fr_1.1fr]">
                        <div className="relative min-h-40 overflow-hidden sm:min-h-[25rem]">{landscape}</div>
                        <div className="flex flex-col items-start justify-center p-6 sm:p-10">
                            <h1 className="max-w-sm text-3xl font-extrabold tracking-tight text-balance sm:text-4xl">
                                Selamat datang di Jilcord!
                            </h1>
                            <p className="hint mt-3 max-w-sm">
                                Mulai ruang obrolanmu sendiri atau gunakan kode undangan dari teman.
                            </p>
                            <div className="mt-7 flex w-full flex-col gap-2 sm:w-auto">
                                <button className="primary" onClick={() => open('create')}>
                                    <Plus size={17} />
                                    Buat komunitas
                                </button>
                                <button className="secondary" onClick={() => open('join')}>
                                    <Ticket size={17} />
                                    Gabung komunitas
                                </button>
                            </div>
                            {voice.notificationSettings && <div className="mt-4">{voice.notificationSettings}</div>}
                        </div>
                    </div>
                </section>
            ) : (
                <div className="flex min-h-0 flex-1 flex-col md:flex-row">
                    <nav
                        aria-label="Daftar komunitas"
                        className="hidden w-16 shrink-0 flex-col items-center gap-2 overflow-y-auto border-r border-line bg-ink py-4 md:flex"
                    >
                        {workspace.communities.map((item) => (
                            <Link
                                key={item.id}
                                href={'/communities/' + item.id}
                                aria-current={community.id === item.id ? 'true' : undefined}
                                aria-label={item.name}
                                title={item.name}
                                className="community-tile"
                            >
                                {Array.from(item.name.trim())[0]?.toLocaleUpperCase('id')}
                            </Link>
                        ))}
                        <div className="my-1 h-px w-6 shrink-0 bg-line" />
                        <button
                            className="community-tile"
                            aria-label="Buat komunitas"
                            title="Buat komunitas"
                            onClick={() => open('create')}
                        >
                            <Plus size={19} />
                        </button>
                        <button
                            className="community-tile"
                            aria-label="Gabung komunitas"
                            title="Gabung komunitas"
                            onClick={() => open('join')}
                        >
                            <Compass size={18} />
                        </button>
                    </nav>
                    <aside className="contents md:flex md:w-56 md:shrink-0 md:flex-col md:border-r md:border-line md:bg-panel lg:w-60">
                        <div
                            id="menu-kanal"
                            className={`min-h-0 flex-1 flex-col bg-panel md:flex ${menu ? 'flex' : 'hidden'}`}
                        >
                            <div className="relative isolate flex min-h-24 shrink-0 items-end gap-1 overflow-hidden border-b border-line px-3 py-2.5 md:min-h-32">
                                <div aria-hidden className="pointer-events-none absolute inset-0 -z-10">
                                    {landscape}
                                </div>
                                <div
                                    aria-hidden
                                    className="absolute inset-0 -z-10 bg-linear-to-t from-ink via-ink/50 to-transparent"
                                />
                                <button
                                    className="inline-flex min-w-0 flex-1 items-center gap-2 rounded-lg px-2 py-1.5 text-left text-base font-extrabold text-white hover:bg-ink/60 focus-visible:outline-offset-0"
                                    aria-label={'Ganti komunitas, ' + community.name}
                                    onClick={() => open('switch')}
                                >
                                    <span className="truncate">{community.name}</span>
                                    <ChevronDown size={16} className="shrink-0" />
                                </button>
                                <button
                                    aria-label="Pengaturan komunitas"
                                    title="Pengaturan komunitas"
                                    className="icon text-white hover:bg-ink/60"
                                    onClick={() => open('settings')}
                                >
                                    <Settings2 size={17} />
                                </button>
                                <button
                                    className="icon text-white md:hidden"
                                    aria-label="Tutup menu"
                                    ref={menuClose}
                                    onClick={() => setMobileMenu(false)}
                                >
                                    <X size={19} />
                                </button>
                            </div>
                            <nav className="min-h-0 flex-1 overflow-y-auto overscroll-contain p-3" aria-label="Kanal">
                                {manage && (
                                    <button
                                        className="mb-4 flex w-full items-center justify-center gap-2 rounded-lg border border-line bg-raised px-3 py-2 font-semibold hover:border-mint/50 hover:text-mint"
                                        onClick={() => open('invite')}
                                    >
                                        <UserRoundPlus size={17} />
                                        Undang teman
                                    </button>
                                )}
                                <div className="mb-2 flex h-9 items-center justify-between px-2">
                                    <h2 className="text-xs font-bold text-muted">Kanal teks</h2>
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
                                        onClick={() => showMenu(false)}
                                        aria-current={c.id === channel.id ? 'page' : undefined}
                                        className={
                                            'menu-row mb-1 ' +
                                            (c.id === channel.id
                                                ? 'bg-mint/10 font-bold text-mint ring-1 ring-inset ring-mint/25'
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
                        <UserDock user={user} status={status} hideMobileProfile={!menu}>
                            {voice.notificationSettings && (
                                <div className={menu ? undefined : 'hidden md:block'}>{voice.notificationSettings}</div>
                            )}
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
                    <section
                        id="percakapan"
                        tabIndex={-1}
                        className={`min-h-0 min-w-0 flex-1 flex-col bg-[#121922] md:flex ${menu ? 'hidden' : 'flex'}`}
                    >
                        <div className="flex min-h-14 shrink-0 items-center gap-2 border-b border-line px-3 md:px-5">
                            <button
                                className="icon md:hidden"
                                aria-label="Menu kanal"
                                ref={menuTrigger}
                                aria-controls="menu-kanal"
                                aria-expanded={menu}
                                onClick={() => setMobileMenu(true)}
                            >
                                <Menu size={19} />
                            </button>
                            <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-mint/10 text-mint">
                                <Hash size={17} />
                            </span>
                            <h1 className="min-w-0 truncate text-base font-extrabold">{channel.name}</h1>
                            {channel.topic && (
                                <p className="ml-2 hidden min-w-0 truncate border-l border-line pl-3 text-xs text-muted lg:block">
                                    {channel.topic}
                                </p>
                            )}
                            <div className="ml-auto flex shrink-0 items-center">
                                <button
                                    aria-label="Cari pesan"
                                    aria-haspopup="dialog"
                                    title="Cari pesan"
                                    className="icon"
                                    onClick={() => open('search')}
                                >
                                    <Search size={18} aria-hidden />
                                </button>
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
                        <aside className="hidden w-56 shrink-0 overflow-y-auto border-l border-line bg-panel xl:block">
                            <h2 className="flex min-h-14 items-center gap-2 border-b border-line px-4 font-bold">
                                <UsersRound size={17} className="text-muted" />
                                Anggota
                                <span className="ml-auto rounded-md bg-raised px-2 py-0.5 text-xs tabular-nums text-muted">
                                    {members.length === 200 ? '200+' : members.length}
                                </span>
                            </h2>
                            <div className="p-2">
                                <MemberList workspace={workspace} open={open} online={online} />
                            </div>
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
