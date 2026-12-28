import { usePage } from '@inertiajs/react';
import { Menu } from 'lucide-react';
import { useState } from 'react';
import type { PropsWithChildren, ReactNode } from 'react';
import { NotificationMenu } from '@/components/admin/notification-menu';
import { UserMenu } from '@/components/admin/user-menu';
import AdminSidebar from '@/components/admin/sidebar';
import { useFlashToast } from '@/hooks/use-flash-toast';
import { useNotifications } from '@/hooks/use-notifications';

type SharedProps = {
    auth: {
        user?: {
            id: number;
            name: string;
            email: string;
            permissions?: string[];
            roles?: string[];
        } | null;
    };
};

type Props = PropsWithChildren<{
    title?: string;
    headerAction?: ReactNode;
}>;

export default function AdminLayout({ children, title, headerAction }: Props) {
    const { auth } = usePage<SharedProps>().props;
    useFlashToast();
    const [mobileOpen, setMobileOpen] = useState(false);
    const { notifications, unreadCount, markAsRead, markAllAsRead } =
        useNotifications();

    return (
        <div className="admin-layout page-motion flex h-dvh overflow-hidden bg-[#F4F6F9] text-[#172B4D] antialiased">
            {/* Backdrop drawer mobile */}
            {mobileOpen && (
                <div
                    aria-hidden
                    className="fixed inset-0 z-40 bg-black/40 backdrop-blur-xs lg:hidden"
                    onClick={() => setMobileOpen(false)}
                />
            )}

            {/* Sidebar — tetap di kiri, tidak ikut tergulir bersama konten */}
            <AdminSidebar
                mobileOpen={mobileOpen}
                onCloseMobile={() => setMobileOpen(false)}
            />

            {/* Kolom konten */}
            <div className="flex min-h-0 min-w-0 flex-1 flex-col">
                {/* Top header — selalu tampil; di luar area scroll konten */}
                <header className="flex h-16 shrink-0 items-center justify-between gap-2 border-b border-[#D9E0E8] bg-white px-3 sm:px-6">
                    <div className="flex min-w-0 items-center gap-1">
                        <button
                            type="button"
                            onClick={() => setMobileOpen(true)}
                            aria-label="Buka menu"
                            className="rounded-lg p-2 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900 lg:hidden"
                        >
                            <Menu className="h-5 w-5" />
                        </button>
                        <h1 className="truncate text-lg font-bold text-[#172B4D]">
                            {title?.trim() || 'Dashboard'}
                        </h1>
                    </div>

                    <div className="flex shrink-0 items-center gap-1 sm:gap-2">
                        {headerAction && (
                            <div className="min-w-0">{headerAction}</div>
                        )}
                        <span
                            aria-hidden
                            className="hidden h-6 w-px bg-[#D9E0E8] sm:block"
                        />
                        <NotificationMenu
                            notifications={notifications}
                            unreadCount={unreadCount}
                            onMarkAsRead={markAsRead}
                            onMarkAllAsRead={markAllAsRead}
                        />
                        <UserMenu user={auth.user} />
                    </div>
                </header>

                {/* Konten utama — satu-satunya area scroll halaman */}
                <main className="min-h-0 flex-1 overflow-y-auto">
                    <div className="mx-auto w-full max-w-7xl p-4 sm:p-6">
                        {children}
                    </div>
                </main>
            </div>
        </div>
    );
}
