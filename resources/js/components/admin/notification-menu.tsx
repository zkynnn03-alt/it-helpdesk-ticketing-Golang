import { Bell } from 'lucide-react';
import { Link, router } from '@inertiajs/react';
import type { AdminNotification } from '@/hooks/use-notifications';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { cn } from '@/lib/utils';

type Props = {
    notifications: AdminNotification[];
    unreadCount: number;
    maxItems?: number;
    onMarkAsRead: (id: string) => void;
    onMarkAllAsRead: () => void;
};

const formatTime = (value: string): string =>
    new Date(value).toLocaleString('id-ID', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });

export function NotificationMenu({
    notifications,
    unreadCount,
    maxItems = 5,
    onMarkAsRead,
    onMarkAllAsRead,
}: Props) {
    const items = notifications.slice(0, maxItems);

    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button
                    variant="ghost"
                    size="icon"
                    className="relative text-[#526174] hover:text-[#172B4D]"
                    aria-label={
                        unreadCount > 0
                            ? `Notifikasi (${unreadCount} belum dibaca)`
                            : 'Notifikasi'
                    }
                >
                    <Bell className="size-5" />
                    {unreadCount > 0 && (
                        <span className="absolute top-0.5 right-0.5 flex h-4.5 min-w-4.5 items-center justify-center rounded-full bg-[#B42318] px-1 text-[9px] leading-none font-bold text-white">
                            {unreadCount > 9 ? '9+' : unreadCount}
                        </span>
                    )}
                </Button>
            </DropdownMenuTrigger>

            <DropdownMenuContent align="end" className="w-80 p-0 sm:w-96">
                <div className="flex items-center justify-between gap-2 px-4 py-2.5">
                    <span className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                        Notifikasi{unreadCount > 0 ? ` (${unreadCount})` : ''}
                    </span>
                    {unreadCount > 0 && (
                        <button
                            type="button"
                            onClick={onMarkAllAsRead}
                            className="text-[11px] font-semibold text-[#174A8B] hover:underline"
                        >
                            Tandai semua dibaca
                        </button>
                    )}
                </div>
                <DropdownMenuSeparator className="mx-0" />

                {items.length === 0 ? (
                    <p className="px-4 py-8 text-center text-xs text-[#526174]">
                        Tidak ada notifikasi
                    </p>
                ) : (
                    <div className="max-h-80 overflow-y-auto">
                        {items.map((item) => (
                            <DropdownMenuItem
                                key={item.id}
                                onSelect={() => {
                                    void onMarkAsRead(item.id);
                                    router.visit(item.data.url);
                                }}
                                className={cn(
                                    'cursor-pointer px-4 py-3',
                                    !item.read_at && 'bg-[#F4F6F9]',
                                )}
                            >
                                <div className="flex min-w-0 items-start gap-2.5">
                                    {!item.read_at && (
                                        <span
                                            aria-hidden
                                            className="mt-1.5 h-2 w-2 shrink-0 rounded-full bg-[#174A8B]"
                                        />
                                    )}
                                    <div className="min-w-0 flex-1">
                                        <p
                                            className={cn(
                                                'text-xs text-[#172B4D]',
                                                !item.read_at &&
                                                    'font-semibold',
                                            )}
                                        >
                                            {item.data.message}
                                        </p>
                                        <p className="mt-0.5 text-[11px] text-[#526174]">
                                            {item.data.ticket_number} ·{' '}
                                            {formatTime(item.created_at)}
                                        </p>
                                    </div>
                                </div>
                            </DropdownMenuItem>
                        ))}
                    </div>
                )}

                <DropdownMenuSeparator className="mx-0" />
                <div className="px-4 py-2.5 text-center">
                    <Link
                        href="/admin/notifikasi"
                        className="text-[11px] font-semibold text-[#174A8B] hover:underline"
                    >
                        Lihat semua notifikasi
                    </Link>
                </div>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
