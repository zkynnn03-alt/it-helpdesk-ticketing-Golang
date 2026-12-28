import { Link, router, usePage } from '@inertiajs/react';
import {
    BarChart3,
    Building,
    CheckSquare,
    ChevronDown,
    ChevronRight,
    Database,
    FileText,
    FolderKanban,
    Layers,
    LayoutDashboard,
    LifeBuoy,
    LogOut,
    PanelLeftClose,
    PanelLeftOpen,
    Shield,
    ShieldCheck,
    Sliders,
    Ticket,
    Users,
    X,
} from 'lucide-react';
import { Fragment, useEffect, useState } from 'react';
import type { LucideIcon } from 'lucide-react';
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from '@/components/ui/tooltip';
import { cn } from '@/lib/utils';

type SharedProps = {
    auth: {
        user?: {
            permissions?: string[];
        } | null;
    };
};

type NavItem = {
    name: string;
    href: string;
    icon: LucideIcon;
};

type NavGroup = {
    label: string;
    icon: LucideIcon;
    items: (NavItem | false)[];
};

type Props = {
    mobileOpen: boolean;
    onCloseMobile: () => void;
};

const COLLAPSE_STORAGE_KEY = 'admin_sidebar_collapsed';
const GROUPS_STORAGE_KEY = 'sidebar_expanded_groups'; // kunci persistensi yang sudah dipakai sebelumnya

export default function AdminSidebar({ mobileOpen, onCloseMobile }: Props) {
    const page = usePage<SharedProps>();
    const url = page.url;
    const userPermissions = page.props.auth?.user?.permissions ?? [];

    const handleLogout = () => {
        router.post('/go-logout');
    };

    const [collapsed, setCollapsed] = useState(false);
    const [groupsLoaded, setGroupsLoaded] = useState(false);
    const [expandedGroups, setExpandedGroups] = useState<
        Record<string, boolean>
    >({});

    useEffect(() => {
        if (typeof window === 'undefined') return;

        const savedCollapsed = localStorage.getItem(COLLAPSE_STORAGE_KEY);
        if (savedCollapsed === '1') {
            setCollapsed(true);
        }

        const savedGroups = localStorage.getItem(GROUPS_STORAGE_KEY);
        if (savedGroups) {
            try {
                setExpandedGroups(JSON.parse(savedGroups));
            } catch {
                // Abaikan; grup tampil terbuka secara default.
            }
        }

        setGroupsLoaded(true);
    }, []);

    useEffect(() => {
        if (typeof window === 'undefined' || !groupsLoaded) return;
        localStorage.setItem(
            GROUPS_STORAGE_KEY,
            JSON.stringify(expandedGroups),
        );
    }, [expandedGroups, groupsLoaded]);

    useEffect(() => {
        if (typeof window === 'undefined' || !groupsLoaded) return;
        localStorage.setItem(COLLAPSE_STORAGE_KEY, collapsed ? '1' : '0');
    }, [collapsed, groupsLoaded]);

    const toggleGroup = (label: string) => {
        setExpandedGroups((prev) => ({
            ...prev,
            [label]: !(prev[label] ?? true),
        }));
    };

    const isActive = (item: NavItem): boolean => {
        if (item.href === '/admin/dashboard') {
            return url === '/admin/dashboard';
        }
        if (item.href === '/admin/tiket') {
            // Sama seperti perilaku lama: form "buat tiket" tidak ikut dianggap aktif.
            return (
                url.startsWith('/admin/tiket') && url !== '/admin/tiket/buat'
            );
        }
        return url.startsWith(item.href);
    };

    const navGroups: NavGroup[] = [
        {
            label: 'Operasional',
            icon: Layers,
            items: [
                { name: 'Daftar Tiket', href: '/admin/tiket', icon: Ticket },
                { name: 'Laporan', href: '/admin/laporan', icon: BarChart3 },
            ],
        },
        {
            label: 'Master Data',
            icon: Database,
            items: [
                {
                    name: 'Kategori',
                    href: '/admin/master/kategori',
                    icon: FolderKanban,
                },
                {
                    name: 'Prioritas',
                    href: '/admin/master/prioritas',
                    icon: Sliders,
                },
                {
                    name: 'Status',
                    href: '/admin/master/status',
                    icon: CheckSquare,
                },
                {
                    name: 'Departemen',
                    href: '/admin/master/departemen',
                    icon: Building,
                },
            ],
        },
        {
            label: 'Manajemen Sistem',
            icon: Shield,
            items: [
                userPermissions.includes('manage users') && {
                    name: 'Pengguna',
                    href: '/admin/users',
                    icon: Users,
                },
                userPermissions.includes('manage roles') && {
                    name: 'Role & Izin',
                    href: '/admin/roles',
                    icon: ShieldCheck,
                },
                userPermissions.includes('view activity log') && {
                    name: 'Log Aktivitas',
                    href: '/admin/logs/activity',
                    icon: FileText,
                },
            ],
        },
    ];

    const visibleGroups = navGroups.filter((group) =>
        group.items.some(Boolean),
    );

    const renderItemLink = (item: NavItem, rail: boolean) => {
        const active = isActive(item);

        const link = (
            <Link
                key={item.href}
                href={item.href}
                onClick={() => onCloseMobile()}
                aria-current={active ? 'page' : undefined}
                className={cn(
                    'interactive-hover flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors duration-200',
                    rail && 'w-full justify-center px-0 py-2',
                    active
                        ? 'bg-[#E8F1FC] font-semibold text-[#174A8B]'
                        : 'text-[#526174] hover:bg-gray-100 hover:text-[#172B4D]',
                )}
            >
                <item.icon
                    className={cn(
                        'h-4 w-4 shrink-0',
                        rail && 'h-5 w-5',
                        active ? 'text-[#174A8B]' : 'text-[#526174]',
                    )}
                />
                <span className={cn(rail && 'sr-only')}>{item.name}</span>
            </Link>
        );

        if (!rail) {
            return link;
        }

        return (
            <Tooltip key={item.href}>
                <TooltipTrigger asChild>{link}</TooltipTrigger>
                <TooltipContent
                    side="right"
                    sideOffset={10}
                    collisionPadding={8}
                >
                    {item.name}
                </TooltipContent>
            </Tooltip>
        );
    };

    const renderGroupHeader = (group: {
        label: string;
        icon: LucideIcon;
        expanded: boolean;
    }) => (
        <button
            type="button"
            onClick={() => toggleGroup(group.label)}
            aria-expanded={group.expanded}
            className="interactive-hover flex w-full items-center gap-2 rounded-lg px-3 py-2 transition-colors hover:bg-[#E8F1FC]"
        >
            <group.icon className="h-4 w-4 text-[#526174]" />
            <span className="flex-1 text-left text-[11px] font-bold tracking-wider text-[#526174] uppercase">
                {group.label}
            </span>
            {group.expanded ? (
                <ChevronDown className="h-3 w-3 text-[#526174] transition-transform duration-300" />
            ) : (
                <ChevronRight className="h-3 w-3 text-[#526174] transition-transform duration-300" />
            )}
        </button>
    );

    return (
        <aside
            aria-label="Menu navigasi admin"
            className={cn(
                'fixed inset-y-0 left-0 z-50 flex w-64 shrink-0 flex-col border-r border-[#D9E0E8] bg-white transition-all duration-200 lg:static lg:h-full lg:translate-x-0',
                mobileOpen ? 'translate-x-0' : '-translate-x-full',
                collapsed && 'lg:w-[72px]',
            )}
        >
            {/*
             * Brand + nav dirender ganda: versi "expanded" tampil di mobile selalu (drawer)
             * dan di desktop saat sidebar tidak dikecilkan; versi "rail" hanya di desktop
             * saat collapsed. Layak digandakan agar tampilan mobile tidak terpengaruh state
             * collapse yang tersimpan di localStorage.
             */}

            {/* Brand — mode expanded */}
            <div
                className={cn(
                    'flex min-h-16 items-center justify-between border-b border-[#D9E0E8] px-5 py-3',
                    collapsed && 'lg:hidden',
                )}
            >
                <Link
                    href="/admin/dashboard"
                    className="flex items-center gap-2.5"
                >
                    <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-[#174A8B] font-bold text-white">
                        <LifeBuoy className="h-4 w-4" />
                    </div>
                    <div className="flex flex-col">
                        <span className="text-sm font-bold tracking-tight text-[#172B4D]">
                            Helpdesk Admin
                        </span>
                        <span className="text-[10px] font-semibold tracking-wider text-[#526174] uppercase">
                            Superadmin IT
                        </span>
                    </div>
                </Link>
                <div className="flex items-center gap-1">
                    <button
                        type="button"
                        onClick={() => setCollapsed(true)}
                        aria-label="Perkecil sidebar"
                        title="Perkecil sidebar"
                        className="hidden rounded-md p-1.5 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 lg:inline-flex"
                    >
                        <PanelLeftClose className="h-5 w-5" />
                    </button>
                    <button
                        type="button"
                        onClick={() => onCloseMobile()}
                        aria-label="Tutup menu"
                        className="rounded-md p-1.5 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 lg:hidden"
                    >
                        <X className="h-5 w-5" />
                    </button>
                </div>
            </div>

            {/* Brand — mode rail (khusus desktop) */}
            <div
                className={cn(
                    'hidden flex-col items-center gap-2 border-b border-[#D9E0E8] px-2 py-3',
                    collapsed ? 'lg:flex' : 'lg:hidden',
                )}
            >
                <Link
                    href="/admin/dashboard"
                    aria-label="Ke halaman dashboard"
                    className="flex h-9 w-9 items-center justify-center rounded-lg bg-[#174A8B] text-white"
                >
                    <LifeBuoy className="h-5 w-5" />
                </Link>
                <button
                    type="button"
                    onClick={() => setCollapsed(false)}
                    aria-label="Perbesar sidebar"
                    title="Perbesar sidebar"
                    className="rounded-md p-1.5 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700"
                >
                    <PanelLeftOpen className="h-5 w-5" />
                </button>
            </div>

            {/* Nav — mode expanded */}
            <nav
                className={cn(
                    'min-h-0 flex-1 space-y-3 overflow-y-auto px-3 py-4',
                    collapsed && 'lg:hidden',
                )}
            >
                <div className="space-y-1">
                    {renderItemLink(
                        {
                            name: 'Dashboard',
                            href: '/admin/dashboard',
                            icon: LayoutDashboard,
                        },
                        false,
                    )}
                </div>

                <div aria-hidden className="h-px bg-[#E4E9F0]" />

                {visibleGroups.map((group) => {
                    const expanded = expandedGroups[group.label] ?? true;

                    return (
                        <div key={group.label} className="space-y-1">
                            {renderGroupHeader({
                                label: group.label,
                                icon: group.icon,
                                expanded,
                            })}

                            <div
                                className={cn(
                                    'ml-1 space-y-0.5 overflow-hidden transition-all duration-200 will-change-transform',
                                    expanded
                                        ? 'mt-1 max-h-[500px] pb-1 opacity-100'
                                        : '-mt-1 max-h-0 pb-0 opacity-0',
                                )}
                            >
                                {group.items
                                    .filter((item): item is NavItem =>
                                        Boolean(item),
                                    )
                                    .map((item) => renderItemLink(item, false))}
                            </div>
                        </div>
                    );
                })}
            </nav>

            {/* Nav — mode rail (khusus desktop) */}
            <nav
                aria-label="Menu navigasi admin (mode kecil)"
                className={cn(
                    'hidden min-h-0 flex-1 flex-col items-center gap-1 overflow-y-auto px-2 py-4',
                    collapsed ? 'lg:flex' : '',
                )}
            >
                {renderItemLink(
                    {
                        name: 'Dashboard',
                        href: '/admin/dashboard',
                        icon: LayoutDashboard,
                    },
                    true,
                )}

                <div
                    aria-hidden
                    className="mx-auto my-2 h-px w-8 rounded-full bg-[#E4E9F0]"
                />

                {visibleGroups.map((group) => (
                    <Fragment key={group.label}>
                        <div
                            aria-hidden
                            className="mx-auto my-2 h-px w-8 rounded-full bg-[#E4E9F0]"
                        />
                        {group.items
                            .filter((item): item is NavItem => Boolean(item))
                            .map((item) => renderItemLink(item, true))}
                    </Fragment>
                ))}
            </nav>

            {/* Logout — mode expanded (mobile + desktop normal) */}
            <div
                className={cn(
                    'shrink-0 border-t border-[#D9E0E8] p-3',
                    collapsed && 'lg:hidden',
                )}
            >
                <button
                    type="button"
                    onClick={handleLogout}
                    className="interactive-hover flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium text-[#526174] transition-colors duration-200 hover:bg-red-50 hover:text-[#B42318] focus-visible:ring-2 focus-visible:ring-[#B42318]/40 focus-visible:outline-none"
                >
                    <LogOut className="h-4 w-4 shrink-0" />
                    <span>Logout</span>
                </button>
            </div>

            {/* Logout — mode rail (desktop diciutkan) */}
            <div
                className={cn(
                    'hidden shrink-0 border-t border-[#D9E0E8] p-2',
                    collapsed ? 'lg:block' : 'lg:hidden',
                )}
            >
                <Tooltip>
                    <TooltipTrigger asChild>
                        <button
                            type="button"
                            onClick={handleLogout}
                            aria-label="Logout"
                            className="interactive-hover flex w-full items-center justify-center rounded-lg px-0 py-2 text-[#526174] transition-colors duration-200 hover:bg-red-50 hover:text-[#B42318] focus-visible:ring-2 focus-visible:ring-[#B42318]/40 focus-visible:outline-none"
                        >
                            <LogOut className="h-5 w-5" />
                        </button>
                    </TooltipTrigger>
                    <TooltipContent
                        side="right"
                        sideOffset={10}
                        collisionPadding={8}
                    >
                        Logout
                    </TooltipContent>
                </Tooltip>
            </div>
        </aside>
    );
}
