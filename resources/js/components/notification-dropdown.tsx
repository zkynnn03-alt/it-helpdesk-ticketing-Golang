import { Bell } from 'lucide-react';
import { useEffect, useState } from 'react';
import { cn } from '@/lib/utils';
import { router } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { useReverbNotifications } from '@/hooks/use-reverb-notifications';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuGroup,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

type Notification = {
    id: string;
    type: string;
    read_at: string | null;
    created_at: string;
    data: {
        ticket_id: number;
        ticket_number: string;
        title: string;
        reporter_name: string;
        action: string;
        message: string;
        url: string;
    };
};

export function NotificationDropdown() {
    const [notifications, setNotifications] = useState<Notification[]>([]);
    const [unreadCount, setUnreadCount] = useState(0);

    async function fetchNotifications() {
        const res = await fetch('/admin/notifikasi');
        const data = await res.json();
        setNotifications(data.notifications);
        setUnreadCount(data.unread_count);
    }

    async function markAsRead(id: string) {
        await fetch(`/admin/notifikasi/${id}/baca`, { method: 'PATCH' });
        await fetchNotifications();
    }

    async function markAllAsRead() {
        await fetch('/admin/notifikasi/semua-baca', { method: 'PATCH' });
        await fetchNotifications();
    }

    useEffect(() => {
        fetchNotifications();
    }, []);

    useReverbNotifications({
        onNewTicket: (e: any) => {
            const newNotification: Notification = {
                id: `reverb-${Date.now()}`,
                type: 'new_ticket',
                read_at: null,
                created_at: new Date().toISOString(),
                data: {
                    ticket_id: e.ticketId,
                    ticket_number: e.ticketNumber,
                    title: e.title,
                    reporter_name: e.reporterName,
                    action: e.action || 'created',
                    message: e.message || 'Tiket baru telah dibuat.',
                    url: e.url || `/admin/tiket/${e.ticketId}`,
                },
            };
            setNotifications((prev) => [newNotification, ...prev]);
            setUnreadCount((prev) => e?.unread_count ?? prev + 1);
        },
    });

    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" className="relative">
                    <Bell className="size-5" />
                    {unreadCount > 0 && (
                        <span className="absolute top-1 right-1 h-2 w-2 rounded-full bg-[#B42318]"></span>
                    )}
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent className="w-80 p-0">
                <DropdownMenuLabel className="px-4 py-3">
                    Notifikasi ({unreadCount})
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                    {notifications.length === 0 ? (
                        <DropdownMenuItem className="px-4 py-3 text-sm text-[#526174]">
                            Tidak ada notifikasi
                        </DropdownMenuItem>
                    ) : (
                        notifications.map((n) => (
                            <DropdownMenuItem
                                key={n.id}
                                className={cn(
                                    'px-4 py-3 text-sm',
                                    !n.read_at ? 'font-medium bg-[#F4F6F9]' : '',
                                )}
                                onClick={() => {
                                    markAsRead(n.id);
                                    router.visit(n.data.url);
                                }}
                            >
                                {n.data.message}
                            </DropdownMenuItem>
                        ))
                    )}
                </DropdownMenuGroup>
                {unreadCount > 0 && (
                    <>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem
                            onClick={markAllAsRead}
                            className="px-4 py-3 text-sm text-[#174A8B]"
                        >
                            Tandai semua sebagai dibaca
                        </DropdownMenuItem>
                    </>
                )}
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
