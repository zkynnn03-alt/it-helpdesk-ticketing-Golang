import PriorityBadge from '@/components/ui/priority-badge';
import StatusBadge from '@/components/ui/status-badge';
import AdminLayout from '@/layouts/admin-layout';
import { FilterBar, FilterDateRange } from '@/components/filter-bar';
import { Head, Link, router } from '@inertiajs/react';
import {
    BarChart3,
    CheckCircle2,
    Clock,
    Download,
    FolderKanban,
    Sliders,
    Ticket,
} from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';

type BreakdownItem = {
    name: string;
    count: number;
    color_token?: string;
};

type TicketItem = {
    id: number;
    ticket_number: string;
    title: string;
    reporter_name: string;
    reporter_department: string;
    created_at: string;
    category?: { name: string } | null;
    priority?: { name: string; color_token: string } | null;
    status: { name: string; color_token: string };
};

type Props = {
    dateFrom: string;
    dateTo: string;
    totalTickets: number;
    byCategory: BreakdownItem[];
    byStatus: BreakdownItem[];
    byPriority: BreakdownItem[];
    tickets: TicketItem[];
};

const getPriorityLabel = (name: string | undefined): string => {
    if (!name) return '-';
    const lower = name.toLowerCase();
    if (lower.includes('critical')) return 'Critical';
    if (lower.includes('high')) return 'Tinggi';
    if (lower.includes('medium')) return 'Sedang';
    if (lower.includes('low')) return 'Rendah';
    return name;
};

const getStatusLabel = (name: string | undefined): string => {
    if (!name) return '-';
    const lower = name.toLowerCase();
    if (lower === 'open') return 'Terbuka';
    if (lower === 'assigned') return 'Ditugaskan';
    if (lower === 'in progress' || lower === 'in_progress') return 'Proses';
    if (lower === 'waiting') return 'Menunggu';
    if (lower === 'resolved') return 'Selesai';
    if (lower === 'closed') return 'Ditutup';
    return name;
};

export default function ReportIndex({
    dateFrom,
    dateTo,
    totalTickets,
    byCategory,
    byStatus,
    byPriority,
    tickets,
}: Props) {
    const [from, setFrom] = useState(dateFrom);
    const [to, setTo] = useState(dateTo);

    const handleFilter = (e: FormEvent) => {
        e.preventDefault();
        router.get('/admin/laporan', {
            date_from: from,
            date_to: to,
        });
    };

    const exportUrl = `/admin/laporan/export?date_from=${encodeURIComponent(from)}&date_to=${encodeURIComponent(to)}`;

    return (
        <AdminLayout
            title="Laporan & Rekapitulasi Tiket"
            headerAction={
                <a
                    href={exportUrl}
                    className="inline-flex items-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-1.5 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70]"
                >
                    <Download className="h-3.5 w-3.5" />
                    <span>Export CSV</span>
                </a>
            }
        >
            <Head title="Laporan Layanan IT Helpdesk" />

            {/* Filter Periode */}
            <FilterBar
                title="Filter Periode Laporan"
                onSubmit={handleFilter}
                submitLabel="Filter Periode"
                // Periode selalu terisi dari server (default bulan berjalan),
                // jadi tanpa Reset dan tanpa badge "filter aktif".
                activeCount={0}
                gridClass="grid grid-cols-1 gap-x-3 gap-y-4 sm:grid-cols-2"
            >
                <FilterDateRange
                    label="Periode Laporan"
                    fromValue={from}
                    toValue={to}
                    onFromChange={setFrom}
                    onToChange={setTo}
                    fromLabel="Tanggal Mulai"
                    toLabel="Tanggal Selesai"
                />
            </FilterBar>

            {/* Header Info */}
            <div className="mb-6">
                <h2 className="text-base font-bold text-[#172B4D]">
                    Rekapitulasi Layanan IT Helpdesk
                </h2>
                <p className="text-xs text-[#526174]">
                    Periode: <strong>{from}</strong> s/d <strong>{to}</strong> ·
                    Total Tiket Masuk:{' '}
                    <strong className="text-[#174A8B]">{totalTickets}</strong>
                </p>
            </div>

            {/* 3 Distribution Cards */}
            <div className="mb-6 grid grid-cols-1 gap-5 md:grid-cols-3">
                {/* Distribusi Status */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white p-4 shadow-2xs">
                    <div className="mb-3 flex items-center gap-2 border-b border-[#D9E0E8] pb-2">
                        <Clock className="h-4 w-4 text-[#174A8B]" />
                        <h3 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Distribusi Status
                        </h3>
                    </div>
                    <div className="space-y-2">
                        {byStatus.map((item) => (
                            <div
                                key={item.name}
                                className="flex items-center justify-between text-xs"
                            >
                                <StatusBadge
                                    name={item.name}
                                    colorToken={item.color_token}
                                />
                                <span className="font-semibold text-[#172B4D]">
                                    {item.count}
                                </span>
                            </div>
                        ))}
                    </div>
                </div>

                {/* Distribusi Kategori */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white p-4 shadow-2xs">
                    <div className="mb-3 flex items-center gap-2 border-b border-[#D9E0E8] pb-2">
                        <FolderKanban className="h-4 w-4 text-[#174A8B]" />
                        <h3 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Distribusi Kategori
                        </h3>
                    </div>
                    <div className="space-y-2">
                        {byCategory.map((item) => (
                            <div
                                key={item.name}
                                className="flex items-center justify-between text-xs"
                            >
                                <span className="truncate pr-2 text-[#526174]">
                                    {item.name}
                                </span>
                                <span className="font-semibold text-[#172B4D]">
                                    {item.count}
                                </span>
                            </div>
                        ))}
                    </div>
                </div>

                {/* Distribusi Prioritas */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white p-4 shadow-2xs">
                    <div className="mb-3 flex items-center gap-2 border-b border-[#D9E0E8] pb-2">
                        <Sliders className="h-4 w-4 text-[#174A8B]" />
                        <h3 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Distribusi Prioritas
                        </h3>
                    </div>
                    <div className="space-y-2">
                        {byPriority.map((item) => (
                            <div
                                key={item.name}
                                className="flex items-center justify-between text-xs"
                            >
                                <PriorityBadge
                                    name={item.name}
                                    colorToken={item.color_token}
                                />
                                <span className="font-semibold text-[#172B4D]">
                                    {item.count}
                                </span>
                            </div>
                        ))}
                    </div>
                </div>
            </div>

            {/* Tabel Tiket dalam Periode */}
            <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs">
                <div className="border-b border-[#D9E0E8] p-4 text-xs font-bold text-[#172B4D]">
                    Rincian Tiket dalam Periode (Maksimal 50 Terkini)
                </div>

                <div className="overflow-hidden overflow-x-auto rounded-b-xl lg:overflow-visible">
                    <table className="w-full text-left text-xs">
                        <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold text-[#526174] uppercase">
                            <tr>
                                <th className="px-4 py-2.5">Nomor Tiket</th>
                                <th className="px-4 py-2.5">Waktu Dibuat</th>
                                <th className="px-4 py-2.5">Kendala</th>
                                <th className="px-4 py-2.5">Pelapor</th>
                                <th className="px-4 py-2.5">Kategori</th>
                                <th className="px-4 py-2.5">Prioritas</th>
                                <th className="px-4 py-2.5">Status</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[#D9E0E8]">
                            {tickets.length === 0 ? (
                                <tr>
                                    <td
                                        colSpan={7}
                                        className="py-8 text-center text-[#526174]"
                                    >
                                        Tidak ada tiket yang tercatat pada
                                        rentang tanggal ini.
                                    </td>
                                </tr>
                            ) : (
                                tickets.map((t) => (
                                    <tr
                                        key={t.id}
                                        className="hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-2.5 font-mono font-bold text-[#174A8B]">
                                            {t.ticket_number}
                                        </td>
                                        <td className="px-4 py-2.5 whitespace-nowrap text-[#526174]">
                                            {new Date(
                                                t.created_at,
                                            ).toLocaleDateString('id-ID')}
                                        </td>
                                        <td className="max-w-xs truncate px-4 py-2.5 font-medium text-[#172B4D]">
                                            {t.title}
                                        </td>
                                        <td className="px-4 py-2.5 text-[#526174]">
                                            {t.reporter_name} (
                                            {t.reporter_department})
                                        </td>
                                        <td className="px-4 py-2.5 text-[#526174]">
                                            {t.category?.name || '-'}
                                        </td>
                                        <td className="px-4 py-2.5">
                                            <PriorityBadge
                                                name={t.priority?.name}
                                                colorToken={
                                                    t.priority?.color_token
                                                }
                                            />
                                        </td>
                                        <td className="px-4 py-2.5">
                                            <StatusBadge
                                                name={t.status.name}
                                                colorToken={
                                                    t.status.color_token
                                                }
                                            />
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </AdminLayout>
    );
}
