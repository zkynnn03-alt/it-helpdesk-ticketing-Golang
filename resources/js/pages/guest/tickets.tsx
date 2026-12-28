import StatusBadge from '@/components/ui/status-badge';
import PriorityBadge from '@/components/ui/priority-badge';
import GuestLayout from '@/layouts/guest-layout';
import { Head, Link, router } from '@inertiajs/react';
import { Search, Ticket, X, RotateCcw } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';

type TicketItem = {
    id: number;
    ticket_number: string;
    reporter_name: string;
    reporter_department: string;
    title: string;
    created_at: string;
    updated_at: string;
    category?: { name: string } | null;
    priority?: { name: string; level: number; color_token: string } | null;
    status: { name: string; color_token: string };
};

type PaginationLink = {
    url?: string | null;
    label: string;
    active: boolean;
};

type Props = {
    tickets: {
        data: TicketItem[];
        links: PaginationLink[];
        total: number;
        from: number;
        to: number;
    };
    filters: {
        reporter_name?: string;
    };
};

export default function GuestTickets({ tickets, filters }: Props) {
    const [reporterName, setReporterName] = useState(filters.reporter_name || '');

    const handleSearch = (e: FormEvent) => {
        e.preventDefault();
        router.get(
            '/tiket-saya',
            {
                reporter_name: reporterName || undefined,
            },
            { preserveState: true }
        );
    };

    const handleReset = () => {
        setReporterName('');
        router.get('/tiket-saya');
    };

    const hasActiveFilter = Boolean(filters.reporter_name);

    return (
        <GuestLayout>
            <Head title="Daftar Tiket Saya" />

            <div className="landing-enter landing-enter-delay-1 mb-6">
                <h1 className="text-2xl font-bold tracking-tight text-[#172B4D]">
                    Daftar Tiket Anda
                </h1>
                <p className="mt-1 text-sm text-[#526174]">
                    Masukkan nama Anda untuk melihat tiket yang pernah Anda buat.
                </p>
            </div>

            {/* Filter Bar */}
            <div className="landing-enter landing-enter-delay-2 bg-white rounded-xl border border-[#D9E0E8] p-4 sm:p-5 shadow-2xs mb-6">
                <form onSubmit={handleSearch} className="space-y-4">
                    <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                        <div className="sm:col-span-2">
                            <label htmlFor="filter-reporter" className="block text-xs font-semibold text-[#172B4D] mb-1">
                                Nama Pelapor <span className="text-[#B42318]">*</span>
                            </label>
                            <div className="relative">
                                <Search className="w-4 h-4 absolute left-3 top-3 text-[#526174]" />
                                <input
                                    id="filter-reporter"
                                    type="text"
                                    value={reporterName}
                                    onChange={(e) => setReporterName(e.target.value)}
                                    placeholder="Contoh: Budi Santoso"
                                    required
                                    className="w-full h-10 pl-9 pr-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                                />
                            </div>
                        </div>

                        <div className="flex items-end">
                            <button
                                type="submit"
                                className="w-full inline-flex items-center justify-center gap-1.5 px-4 py-2.5 text-xs font-semibold text-white bg-[#174A8B] hover:bg-[#123B70] rounded-lg shadow-2xs transition-colors"
                            >
                                <Search className="w-3.5 h-3.5" />
                                <span>Cari Tiket</span>
                            </button>
                        </div>
                    </div>

                    {hasActiveFilter && (
                        <div className="flex items-center justify-end pt-2 border-t border-gray-100">
                            <button
                                type="button"
                                onClick={handleReset}
                                className="inline-flex items-center gap-1 px-3 py-1.5 text-xs font-medium text-[#526174] hover:text-[#B42318] hover:bg-red-50 rounded-lg transition-colors"
                            >
                                <RotateCcw className="w-3.5 h-3.5" />
                                <span>Reset Filter</span>
                            </button>
                        </div>
                    )}
                </form>
            </div>

            {/* Ticket List */}
            <div className="landing-enter landing-enter-delay-3 bg-white rounded-xl border border-[#D9E0E8] shadow-2xs overflow-hidden">
                {filters.reporter_name ? (
                    tickets.data.length === 0 ? (
                        <div className="p-12 text-center text-[#526174]">
                            <Ticket className="w-12 h-12 text-gray-300 mx-auto mb-3" />
                            <h3 className="text-sm font-semibold text-[#172B4D]">Belum ada tiket</h3>
                            <p className="text-xs mt-1 max-w-sm mx-auto">
                                Tidak ditemukan tiket untuk nama <strong>{filters.reporter_name}</strong>.
                            </p>
                        </div>
                    ) : (
                        <>
                            <div className="p-4 border-b border-[#D9E0E8] flex items-center justify-between text-xs text-[#526174]">
                                <span>
                                    Menampilkan <strong>{tickets.from || 0} - {tickets.to || 0}</strong> dari <strong>{tickets.total}</strong> tiket untuk <strong>{filters.reporter_name}</strong>
                                </span>
                            </div>
                            <div className="divide-y divide-[#D9E0E8]/70">
                                {tickets.data.map((ticket) => (
                                    <Link
                                        key={ticket.id}
                                        href={`/status/${ticket.ticket_number}`}
                                        className="p-4 hover:bg-gray-50 flex flex-col sm:flex-row sm:items-center justify-between gap-3 transition-colors block"
                                    >
                                        <div className="min-w-0 flex-1">
                                            <div className="flex items-center gap-2 mb-1 flex-wrap">
                                                <span className="font-mono text-xs font-bold text-[#174A8B]">
                                                    {ticket.ticket_number}
                                                </span>
                                                <StatusBadge
                                                    name={ticket.status.name}
                                                    colorToken={ticket.status.color_token}
                                                />
                                                <PriorityBadge
                                                    name={ticket.priority?.name}
                                                    level={ticket.priority?.level}
                                                    colorToken={ticket.priority?.color_token}
                                                />
                                            </div>
                                            <h3 className="text-sm font-semibold text-[#172B4D] truncate">
                                                {ticket.title}
                                            </h3>
                                            <p className="text-xs text-[#526174] mt-0.5">
                                                Departemen: <span className="text-[#172B4D] font-medium">{ticket.reporter_department}</span>
                                                {ticket.category && ` · Kategori: ${ticket.category.name}`}
                                            </p>
                                        </div>
                                        <div className="text-xs text-[#526174] sm:text-right shrink-0">
                                            <div className="flex items-center sm:justify-end gap-1">
                                                <span className="font-medium text-[#174A8B] flex items-center sm:justify-end gap-1">
                                                    <span>Lihat Detail</span>
                                                </span>
                                            </div>
                                            <div className="text-[11px] text-[#526174] mt-1 sm:mt-0">
                                                Dibuat: {new Date(ticket.created_at).toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' })}
                                            </div>
                                        </div>
                                    </Link>
                                ))}
                            </div>

                            {/* Pagination */}
                            {tickets.links && tickets.links.length > 3 && (
                                <div className="p-4 border-t border-[#D9E0E8] flex items-center justify-center gap-1 text-xs">
                                    {tickets.links.map((link, idx) => {
                                        if (!link.url) {
                                            return (
                                                <span
                                                    key={idx}
                                                    className="px-3 py-1.5 rounded text-gray-400 select-none"
                                                    dangerouslySetInnerHTML={{ __html: link.label }}
                                                />
                                            );
                                        }
                                        return (
                                            <Link
                                                key={idx}
                                                href={link.url}
                                                preserveState
                                                className={`px-3 py-1.5 rounded transition-colors ${
                                                    link.active
                                                        ? 'bg-[#174A8B] text-white font-semibold'
                                                        : 'text-[#172B4D] hover:bg-gray-100'
                                                }`}
                                                dangerouslySetInnerHTML={{ __html: link.label }}
                                            />
                                        );
                                    })}
                                </div>
                            )}
                        </>
                    )
                ) : (
                    <div className="p-12 text-center text-[#526174]">
                        <Ticket className="w-12 h-12 text-gray-300 mx-auto mb-3" />
                        <h3 className="text-sm font-semibold text-[#172B4D]">Masukkan Nama Pelapor</h3>
                        <p className="text-xs mt-1 max-w-sm mx-auto">
                            Isi nama Anda pada filter di atas untuk melihat daftar tiket yang Anda buat.
                        </p>
                    </div>
                )}
            </div>
        </GuestLayout>
    );
}