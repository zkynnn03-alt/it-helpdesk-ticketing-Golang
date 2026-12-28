import PriorityBadge from '@/components/ui/priority-badge';
import StatusBadge from '@/components/ui/status-badge';
import AdminLayout from '@/layouts/admin-layout';
import {
    FILTER_CONTROL_CLASS,
    FilterBar,
    FilterDateRange,
    FilterField,
    FilterSearchField,
    FilterSelect,
} from '@/components/filter-bar';
import { Head, Link, router } from '@inertiajs/react';
import { Edit3, Eye, PlusCircle, RotateCcw, Ticket, Trash2 } from 'lucide-react';
import { TablePagination } from '@/components/table-pagination';
import { TableSummary } from '@/components/table-summary';
import type { PaginationLink } from '@/components/table-pagination';
import { useConfirm } from '@/hooks/use-confirm';
import { useState } from 'react';
import type { FormEvent } from 'react';

type Category = { id: number; name: string };
type Priority = {
    id: number;
    name: string;
    level: number;
    color_token: string;
};
type Status = { id: number; name: string; order: number; color_token: string };
type Department = { id: number; name: string; code?: string | null };

type TicketItem = {
    id: number;
    ticket_number: string;
    reporter_name: string;
    reporter_department: string;
    title: string;
    pic?: { id: number; name: string } | null;
    department_id?: number | null;
    department?: { id: number; name: string; code?: string | null } | null;
    updated_at: string;
    created_at: string;
    category?: { name: string } | null;
    priority?: { name: string; level: number; color_token: string } | null;
    status: { name: string; color_token: string };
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
        keyword?: string;
        status_id?: string;
        priority_id?: string;
        category_id?: string;
        department_id?: string;
        pic_id?: string;
        reporter_name?: string;
        date_from?: string;
        date_to?: string;
    };
    categories: Category[];
    departments: Department[];
    priorities: Priority[];
    statuses: Status[];
    picUsers: { id: number; name: string }[];
    canDelete: boolean;
};

export default function TicketIndex({
    tickets,
    filters,
    categories,
    departments,
    priorities,
    statuses,
    picUsers,
    canDelete,
}: Props) {
    const confirm = useConfirm({
        title: 'Hapus Tiket',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });
    const [keyword, setKeyword] = useState(filters.keyword || '');
    const [statusId, setStatusId] = useState(filters.status_id || '');
    const [priorityId, setPriorityId] = useState(filters.priority_id || '');
    const [categoryId, setCategoryId] = useState(filters.category_id || '');
    const [departmentId, setDepartmentId] = useState(
        filters.department_id || '',
    );
    const [picId, setPicId] = useState(filters.pic_id || '');
    const [reporterName, setReporterName] = useState(
        filters.reporter_name || '',
    );
    const [dateFrom, setDateFrom] = useState(filters.date_from || '');
    const [dateTo, setDateTo] = useState(filters.date_to || '');

    const handleSearch = (e: FormEvent) => {
        e.preventDefault();
        router.get(
            '/admin/tiket',
            {
                keyword: keyword || undefined,
                status_id: statusId || undefined,
                priority_id: priorityId || undefined,
                category_id: categoryId || undefined,
                department_id: departmentId || undefined,
                pic_id: picId || undefined,
                reporter_name: reporterName || undefined,
                date_from: dateFrom || undefined,
                date_to: dateTo || undefined,
            },
            { preserveState: true },
        );
    };

    const handleReset = () => {
        setKeyword('');
        setStatusId('');
        setPriorityId('');
        setCategoryId('');
        setDepartmentId('');
        setPicId('');
        setReporterName('');
        setDateFrom('');
        setDateTo('');
        router.get('/admin/tiket');
    };

    const handleDelete = async (ticket: TicketItem) => {
        const confirmed = await confirm(
            `Tiket ${ticket.ticket_number} — ${ticket.title} akan dihapus permanen beserta riwayat dan bukti fotonya.`,
        );

        if (confirmed) {
            router.delete(`/admin/tiket/${ticket.id}`, {
                preserveScroll: true,
            });
        }
    };

    const filterSources = [
        filters.keyword,
        filters.status_id,
        filters.priority_id,
        filters.category_id,
        filters.department_id,
        filters.pic_id,
        filters.reporter_name,
        filters.date_from,
        filters.date_to,
    ];
    const activeFilterCount = filterSources.filter(Boolean).length;
    const hasActiveFilters = filterSources.some(Boolean);

    return (
        <AdminLayout
            title="Kelola Tiket Kendala"
            headerAction={
                <Link
                    href="/admin/tiket/buat"
                    className="inline-flex items-center gap-1.5 rounded-lg bg-[#174A8B] px-3.5 py-1.5 text-xs font-semibold text-white shadow-xs transition-colors hover:bg-[#123B70] sm:text-sm"
                >
                    <PlusCircle className="h-4 w-4" />
                    <span>Buat Tiket atas Nama</span>
                </Link>
            }
        >
            <Head title="Daftar Tiket Kendala" />

            {/* Filter & Search Bar */}
            <FilterBar
                title="Filter & Pencarian Tiket"
                onSubmit={handleSearch}
                onReset={handleReset}
                activeCount={activeFilterCount}
            >
                <FilterSearchField
                    label="Cari Tiket / Pelapor"
                    id="search-keyword"
                    value={keyword}
                    onChange={setKeyword}
                    placeholder="Nomor tiket, judul, atau nama pelapor..."
                />

                <FilterField label="Status" htmlFor="filter-status">
                    <FilterSelect
                        id="filter-status"
                        value={statusId}
                        onChange={(e) => setStatusId(e.target.value)}
                    >
                        <option value="">Semua Status</option>
                        {statuses.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterField label="Prioritas" htmlFor="filter-priority">
                    <FilterSelect
                        id="filter-priority"
                        value={priorityId}
                        onChange={(e) => setPriorityId(e.target.value)}
                    >
                        <option value="">Semua Prioritas</option>
                        {priorities.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterField label="Kategori" htmlFor="filter-category">
                    <FilterSelect
                        id="filter-category"
                        value={categoryId}
                        onChange={(e) => setCategoryId(e.target.value)}
                    >
                        <option value="">Semua Kategori</option>
                        {categories.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterField label="Departemen" htmlFor="filter-department">
                    <FilterSelect
                        id="filter-department"
                        value={departmentId}
                        onChange={(e) => setDepartmentId(e.target.value)}
                    >
                        <option value="">Semua Departemen</option>
                        {departments.map((d) => (
                            <option key={d.id} value={d.id}>
                                {d.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterField label="PIC" htmlFor="filter-pic">
                    <FilterSelect
                        id="filter-pic"
                        value={picId}
                        onChange={(e) => setPicId(e.target.value)}
                    >
                        <option value="">Semua Petugas (PIC)</option>
                        {picUsers.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>

                <FilterField
                    label="Nama Pelapor"
                    htmlFor="filter-reporter-name"
                >
                    <input
                        id="filter-reporter-name"
                        type="text"
                        value={reporterName}
                        onChange={(e) => setReporterName(e.target.value)}
                        placeholder="Nama pelapor..."
                        className={FILTER_CONTROL_CLASS}
                    />
                </FilterField>

                <FilterDateRange
                    label="Rentang Tanggal"
                    fromValue={dateFrom}
                    toValue={dateTo}
                    onFromChange={setDateFrom}
                    onToChange={setDateTo}
                    fromId="filter-date-from"
                    toId="filter-date-to"
                />
            </FilterBar>

            {/* Ticket Table / List */}
            <div className="min-w-0 rounded-xl border border-[#D9E0E8] bg-white shadow-2xs">
                <TableSummary
                    from={tickets.from}
                    to={tickets.to}
                    total={tickets.total}
                    itemLabel="tiket"
                />

                {tickets.data.length === 0 ? (
                    <div className="p-12 text-center text-[#526174]">
                        <Ticket className="mx-auto mb-3 h-12 w-12 text-gray-300" />
                        <h3 className="text-sm font-semibold text-[#172B4D]">
                            Belum ada tiket yang sesuai
                        </h3>
                        <p className="mx-auto mt-1 max-w-sm text-xs">
                            Tidak ditemukan tiket dengan parameter filter yang
                            Anda pilih. Coba sesuaikan kata kunci atau reset
                            filter.
                        </p>
                        {hasActiveFilters && (
                            <button
                                type="button"
                                onClick={handleReset}
                                className="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-[#E8F1FC] px-4 py-2 text-xs font-semibold text-[#174A8B] transition-colors hover:bg-[#174A8B] hover:text-white"
                            >
                                <RotateCcw className="h-3.5 w-3.5" />
                                <span>Reset Semua Filter</span>
                            </button>
                        )}
                    </div>
                ) : (
                    <div className="w-full max-w-full overflow-x-auto rounded-b-xl">
                        <table className="w-full min-w-[960px] text-left text-xs sm:text-sm">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold tracking-wider text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Nomor Tiket
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Prioritas
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        PIC
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Kendala / Judul
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Pelapor
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Kategori
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Departemen
                                    </th>
                                    <th className="px-4 py-3 whitespace-nowrap">
                                        Status
                                    </th>
                                    <th className="px-4 py-3 text-right whitespace-nowrap">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]/70">
                                {tickets.data.map((ticket) => (
                                    <tr
                                        key={ticket.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3.5 font-mono font-bold whitespace-nowrap text-[#174A8B]">
                                            <Link
                                                href={`/admin/tiket/${ticket.id}`}
                                                className="hover:underline"
                                            >
                                                {ticket.ticket_number}
                                            </Link>
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap">
                                            <PriorityBadge
                                                name={ticket.priority?.name}
                                                level={ticket.priority?.level}
                                                colorToken={
                                                    ticket.priority?.color_token
                                                }
                                            />
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap text-[#526174]">
                                            {ticket.pic ? (
                                                <span className="font-medium text-[#172B4D]">
                                                    {ticket.pic.name}
                                                </span>
                                            ) : (
                                                <span className="text-gray-400 italic">
                                                    Belum ada
                                                </span>
                                            )}
                                        </td>
                                        <td className="max-w-xs truncate px-4 py-3.5 font-medium text-[#172B4D]">
                                            <Link
                                                href={`/admin/tiket/${ticket.id}`}
                                                className="hover:text-[#174A8B]"
                                            >
                                                {ticket.title}
                                            </Link>
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap">
                                            <span className="block font-medium text-[#172B4D]">
                                                {ticket.reporter_name}
                                            </span>
                                            <span className="text-[11px] text-[#526174]">
                                                {ticket.reporter_department}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap text-[#526174]">
                                            {ticket.category?.name || '-'}
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap text-[#526174]">
                                            {ticket.department?.name || '-'}
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap">
                                            <StatusBadge
                                                name={ticket.status.name}
                                                colorToken={
                                                    ticket.status.color_token
                                                }
                                            />
                                        </td>
                                        <td className="px-4 py-3.5 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1.5">
                                                <Link
                                                    href={`/admin/tiket/${ticket.id}`}
                                                    className="rounded-md p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Lihat Detail Tiket"
                                                >
                                                    <Eye className="h-4 w-4" />
                                                </Link>
                                                <Link
                                                    href={`/admin/tiket/${ticket.id}/edit`}
                                                    className="rounded-md p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Edit / Tindak Lanjuti"
                                                >
                                                    <Edit3 className="h-4 w-4" />
                                                </Link>
                                                {canDelete && (
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            handleDelete(ticket)
                                                        }
                                                        className="rounded-md p-1.5 text-[#B42318] transition-colors hover:bg-red-50"
                                                        title="Hapus Tiket"
                                                    >
                                                        <Trash2 className="h-4 w-4" />
                                                    </button>
                                                )}
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                {/* Pagination */}
                <TablePagination
                    links={tickets.links}
                    ariaLabel="Navigasi halaman daftar tiket"
                />
            </div>
        </AdminLayout>
    );
}
