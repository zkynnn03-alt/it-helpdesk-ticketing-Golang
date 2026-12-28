import AdminLayout from '@/layouts/admin-layout';
import {
    markAllNotificationsAsRead,
    markNotificationAsRead,
} from '@/hooks/use-notifications';
import { Head, Link, router } from '@inertiajs/react';
import { useEffect } from 'react';
import { Bell, Clock, ChevronRight, Ticket } from 'lucide-react';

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

type PaginationLink = {
    url: string | null;
    label: string;
    active: boolean;
};

type Props = {
    notifications: {
        current_page: number;
        data: Notification[];
        first_page_url: string | null;
        from: number | null;
        last_page: number;
        last_page_url: string | null;
        links: PaginationLink[];
        next_page_url: string | null;
        path: string;
        per_page: number;
        prev_page_url: string | null;
        to: number | null;
        total: number;
    };
    unread_count: number;
};

const formatWaktu = (iso: string): string => {
    return new Intl.DateTimeFormat('id-ID', {
        timeZone: 'Asia/Jakarta',
        dateStyle: 'medium',
        timeStyle: 'short',
    }).format(new Date(iso));
};

export default function NotificationsPage({ notifications, unread_count }: Props) {
    const { data, links, current_page, last_page, prev_page_url, next_page_url, total } = notifications;

    useEffect(() => {
        let isReloading = false;
        const interval = window.setInterval(() => {
            if (isReloading || document.visibilityState === 'hidden') {
                return;
            }
            isReloading = true;
            router.reload({
                showProgress: false,
                onFinish: () => {
                    isReloading = false;
                },
            });
        }, 15000);
        return () => window.clearInterval(interval);
    }, []);

    async function markAsRead(id: string) {
        if (await markNotificationAsRead(id)) {
            router.reload({ showProgress: false });
        }
    }

    async function markAllAsRead() {
        if (await markAllNotificationsAsRead()) {
            router.reload({ showProgress: false });
        }
    }

    return (
        <AdminLayout title="Notifikasi">
            <Head title="Notifikasi" />

            <div className="space-y-6">
                <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-bold text-[#172B4D]">Notifikasi</h1>
                        <p className="text-sm text-[#526174]">
                            Kelola notifikasi tiket yang masuk.
                        </p>
                    </div>

                    {unread_count > 0 && (
                        <button
                            onClick={markAllAsRead}
                            className="inline-flex items-center gap-1.5 px-3.5 py-1.5 text-xs sm:text-sm font-semibold text-[#174A8B] bg-[#E8F1FC] hover:bg-[#D0E3F5] rounded-lg transition-colors"
                        >
                            <Bell className="w-4 h-4" />
                            <span>Tandai semua sebagai dibaca</span>
                        </button>
                    )}
                </div>

                <div className="bg-white border border-[#D9E0E8] rounded-lg shadow-sm overflow-hidden">
                    {data.length === 0 ? (
                        <div className="px-6 py-8 text-center">
                            <Clock className="mx-auto w-12 h-12 text-[#D9E0E8] mb-3" />
                            <p className="text-sm text-[#526174]">
                                Belum ada notifikasi.
                            </p>
                        </div>
                    ) : (
                        <div className="divide-y divide-[#D9E0E8]">
                            {data.map((n) => (
                                <div
                                    key={n.id}
                                    className={`flex items-center gap-3 px-6 py-4 transition-colors ${
                                        !n.read_at ? 'bg-[#F4F6F9]' : 'hover:bg-gray-50'
                                    }`}
                                >
                                    <div className="w-8 h-8 rounded-full flex items-center justify-center shrink-0">
                                        {!n.read_at ? (
                                            <Bell className="w-4 h-4 text-[#174A8B]" />
                                        ) : (
                                            <Ticket className="w-4 h-4 text-[#526174]" />
                                        )}
                                    </div>

                                    <div className="flex-1 min-w-0">
                                        <p className="text-sm font-medium text-[#172B4D] truncate">
                                            {n.data.message}
                                        </p>
                                        <p className="text-xs text-[#526174] truncate">
                                            {n.data.ticket_number} &middot; {n.data.reporter_name}
                                        </p>
                                        <p className="text-xs text-[#526174] truncate">
                                            {formatWaktu(n.created_at)}
                                        </p>
                                    </div>

                                    <div className="flex items-center gap-2">
                                        {!n.read_at && (
                                            <span className="inline-flex items-center justify-center w-2 h-2 rounded-full bg-[#B42318]" />
                                        )}
                                        <Link
                                            href={n.data.url}
                                            onClick={() => {
                                                markAsRead(n.id);
                                                router.visit(n.data.url);
                                            }}
                                            className="text-xs text-[#174A8B] hover:underline flex items-center gap-1"
                                        >
                                            <ChevronRight className="w-3 h-3" />
                                            <span>Lihat tiket</span>
                                        </Link>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>

                {total > 0 && (
                    <div className="flex items-center justify-between px-6 py-4 border-t border-[#D9E0E8] bg-gray-50/50">
                        <p className="text-xs text-[#526174]">
                            Menampilkan {data.length} dari {total} notifikasi
                        </p>

                        <div className="flex items-center gap-2">
                            <button
                                onClick={() => router.visit(prev_page_url || '')}
                                disabled={!prev_page_url}
                                className="px-3 py-1.5 text-sm rounded-md disabled:opacity-50 disabled:cursor-not-allowed transition-colors bg-white border border-[#D9E0E8] text-[#526174] hover:bg-gray-50 disabled:hover:bg-white"
                            >
                                Sebelumnya
                            </button>

                            <span className="text-sm text-[#526174]">
                                Halaman {current_page} dari {last_page}
                            </span>

                            <button
                                onClick={() => router.visit(next_page_url || '')}
                                disabled={!next_page_url}
                                className="px-3 py-1.5 text-sm rounded-md disabled:opacity-50 disabled:cursor-not-allowed transition-colors bg-white border border-[#D9E0E8] text-[#526174] hover:bg-gray-50 disabled:hover:bg-white"
                            >
                                Selanjutnya
                            </button>
                        </div>
                    </div>
                )}
            </div>
        </AdminLayout>
    );
}
