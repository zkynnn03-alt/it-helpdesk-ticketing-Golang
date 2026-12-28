import { router, usePage } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';
import { toast } from 'sonner';
import { useReverbNotifications } from '@/hooks/use-reverb-notifications';

export type AdminNotification = {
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
    unread_count?: number;
};

const NOTIFICATIONS_ENDPOINT = '/admin/notifikasi';

function getCsrfToken(): string {
    return (
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')
            ?.content ?? ''
    );
}

function apiHeaders(method: 'GET' | 'PATCH'): HeadersInit {
    const headers: Record<string, string> = {
        Accept: 'application/json',
        'X-Requested-With': 'XMLHttpRequest',
    };

    if (method === 'PATCH') {
        headers['X-CSRF-TOKEN'] = getCsrfToken();
    }

    return headers;
}

export function dispatchLoadingDelta(delta: 1 | -1): void {
    if (typeof window === 'undefined') {
        return;
    }

    window.dispatchEvent(new CustomEvent('helpdesk:loading', { detail: { delta } }));
}

async function patchNotificationAction(
    url: string,
    successMessage: string,
    errorMessage: string,
): Promise<boolean> {
    dispatchLoadingDelta(1);
    try {
        const res = await fetch(url, {
            method: 'PATCH',
            headers: apiHeaders('PATCH'),
        });
        if (!res.ok) {
            toast.error('Tindakan tidak berhasil', { description: errorMessage });
            return false;
        }
        toast.success('Berhasil', { description: successMessage });
        return true;
    } catch {
        toast.error('Tindakan tidak berhasil', { description: errorMessage });
        return false;
    } finally {
        dispatchLoadingDelta(-1);
    }
}

export function markNotificationAsRead(id: string): Promise<boolean> {
    return patchNotificationAction(
        `${NOTIFICATIONS_ENDPOINT}/${id}/baca`,
        'Notifikasi ditandai sudah dibaca.',
        'Gagal menandai notifikasi sebagai dibaca.',
    );
}

export function markAllNotificationsAsRead(): Promise<boolean> {
    return patchNotificationAction(
        `${NOTIFICATIONS_ENDPOINT}/semua-baca`,
        'Semua notifikasi ditandai sudah dibaca.',
        'Gagal menandai semua notifikasi sebagai dibaca.',
    );
}

export function useNotifications() {
    const { unread_count: sharedUnreadCount } = usePage<SharedProps>().props;
    const [notifications, setNotifications] = useState<AdminNotification[]>([]);
    const [unreadCount, setUnreadCount] = useState(sharedUnreadCount ?? 0);

    const fetchNotifications = useCallback(async () => {
        try {
            const res = await fetch(NOTIFICATIONS_ENDPOINT, {
                headers: apiHeaders('GET'),
            });
            if (!res.ok) {
                return;
            }

            const payload = (await res.json()) as {
                notifications?: { data?: AdminNotification[] };
                unread_count?: number;
            };

            setNotifications(payload.notifications?.data ?? []);
            setUnreadCount(payload.unread_count ?? 0);
        } catch {
            // Abaikan kegagalan jaringan; daftar terakhir tetap ditampilkan.
        }
    }, []);

    const markAsRead = useCallback(
        async (id: string) => {
            if (await markNotificationAsRead(id)) {
                await fetchNotifications();
            }
        },
        [fetchNotifications],
    );

    const markAllAsRead = useCallback(async () => {
        if (await markAllNotificationsAsRead()) {
            await fetchNotifications();
        }
    }, [fetchNotifications]);

    // Nyalakan Reverb di sini saja: satu subscription di seluruh aplikasi admin.
    useReverbNotifications({
        onNewTicket: (event) => {
            setUnreadCount((prev) => event?.unread_count ?? prev + 1);
            void fetchNotifications();
        },
        onTicketResolved: () => {
            void fetchNotifications();
            router.reload({ showProgress: false });
        },
    });

    useEffect(() => {
        void fetchNotifications();
    }, [fetchNotifications]);

    // Sinkronkan dengan prop bersama setiap kali halaman baru dimuat (layout tetap hidup).
    useEffect(() => {
        setUnreadCount(sharedUnreadCount ?? 0);
    }, [sharedUnreadCount]);

    useEffect(() => {
        return router.on('success', () => {
            void fetchNotifications();
        });
    }, [fetchNotifications]);

    return {
        notifications,
        unreadCount,
        fetchNotifications,
        markAsRead,
        markAllAsRead,
    };
}
