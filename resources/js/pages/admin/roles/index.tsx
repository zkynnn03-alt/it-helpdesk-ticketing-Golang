import AdminLayout from '@/layouts/admin-layout';
import { FilterBar, FilterSearchField } from '@/components/filter-bar';
import { Head, Link, router } from '@inertiajs/react';
import { PlusCircle, Trash2, Edit3, ShieldCheck } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import { TablePagination } from '@/components/table-pagination';
import { TableSummary } from '@/components/table-summary';
import type { PaginationLink } from '@/components/table-pagination';

type RoleItem = {
    id: number;
    name: string;
    permissions: { id: number; name: string }[];
};

type PermissionItem = { id: number; name: string };

type Props = {
    roles: {
        data: RoleItem[];
        links: PaginationLink[];
        total: number;
        from: number;
        to: number;
    };
    permissions: PermissionItem[];
    filters: {
        keyword?: string;
    };
};

export default function RoleIndex({ roles, permissions, filters = {} }: Props) {
    const [keyword, setKeyword] = useState(filters.keyword || '');
    const confirm = useConfirm({
        title: 'Hapus Role',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    const handleSearch = (e: FormEvent) => {
        e.preventDefault();
        router.get(
            '/admin/roles',
            {
                keyword: keyword || undefined,
            },
            { preserveState: true },
        );
    };

    const handleReset = () => {
        setKeyword('');
        router.get('/admin/roles');
    };

    const filterSources = [filters.keyword];
    const activeFilterCount = filterSources.filter(Boolean).length;
    const hasActiveFilters = filterSources.some(Boolean);

    return (
        <AdminLayout
            title="Manajemen Role & Izin"
            headerAction={
                <Link
                    href="/admin/roles/create"
                    className="inline-flex items-center gap-1.5 rounded-lg bg-[#174A8B] px-3.5 py-1.5 text-xs font-semibold text-white shadow-xs transition-colors hover:bg-[#123B70] sm:text-sm"
                >
                    <PlusCircle className="h-4 w-4" />
                    <span>Tambah Role</span>
                </Link>
            }
        >
            <Head title="Manajemen Role & Izin" />

            {/* Filter & Search Bar */}
            <FilterBar
                title="Filter & Pencarian Role"
                onSubmit={handleSearch}
                onReset={handleReset}
                activeCount={activeFilterCount}
                gridClass="grid grid-cols-1 gap-x-3 gap-y-4 sm:grid-cols-2"
            >
                <FilterSearchField
                    label="Cari Nama Role"
                    id="search-keyword"
                    value={keyword}
                    onChange={setKeyword}
                    placeholder="Nama role..."
                />
            </FilterBar>

            {/* Role Table */}
            <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs">
                <TableSummary
                    from={roles.from}
                    to={roles.to}
                    total={roles.total}
                    itemLabel="role"
                />

                {roles.data.length === 0 ? (
                    <div className="p-12 text-center text-[#526174]">
                        <ShieldCheck className="mx-auto mb-3 h-12 w-12 text-gray-300" />
                        <h3 className="text-sm font-semibold text-[#172B4D]">
                            Belum ada role yang sesuai
                        </h3>
                        <p className="mx-auto mt-1 max-w-sm text-xs">
                            Tidak ditemukan role dengan parameter filter yang
                            Anda pilih.
                        </p>
                        {hasActiveFilters && (
                            <button
                                type="button"
                                onClick={handleReset}
                                className="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-[#E8F1FC] px-4 py-2 text-xs font-semibold text-[#174A8B] transition-colors hover:bg-[#174A8B] hover:text-white"
                            >
                                <Trash2 className="h-3.5 w-3.5" />
                                <span>Reset Semua Filter</span>
                            </button>
                        )}
                    </div>
                ) : (
                    <div className="overflow-hidden overflow-x-auto rounded-b-xl lg:overflow-visible">
                        <table className="w-full text-left text-xs sm:text-sm">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold tracking-wider text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-3">Nama Role</th>
                                    <th className="px-4 py-3">
                                        Izin (Permission)
                                    </th>
                                    <th className="px-4 py-3 text-right">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]/70">
                                {roles.data.map((role) => (
                                    <tr
                                        key={role.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3.5 font-medium whitespace-nowrap text-[#172B4D]">
                                            {role.name}
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap">
                                            {role.permissions?.length > 0 ? (
                                                <div className="flex flex-wrap gap-1">
                                                    {role.permissions?.map(
                                                        (p) => (
                                                            <span
                                                                key={p.id}
                                                                className="rounded-full bg-[#E8F1FC] px-2 py-0.5 text-[10px] font-medium text-[#174A8B]"
                                                            >
                                                                {p.name}
                                                            </span>
                                                        ),
                                                    )}
                                                </div>
                                            ) : (
                                                <span className="text-[10px] text-gray-400 italic">
                                                    Tanpa izin
                                                </span>
                                            )}
                                        </td>
                                        <td className="px-4 py-3.5 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1.5">
                                                <Link
                                                    href={`/admin/roles/${role.id}/edit`}
                                                    className="rounded-md p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Edit Role"
                                                >
                                                    <Edit3 className="h-4 w-4" />
                                                </Link>
                                                {role.name !== 'Superadmin' && (
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            confirm(
                                                                `Role "${role.name}" akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
                                                            ).then(
                                                                (confirmed) => {
                                                                    if (
                                                                        confirmed
                                                                    ) {
                                                                        router.delete(
                                                                            `/admin/roles/${role.id}`,
                                                                        );
                                                                    }
                                                                },
                                                            );
                                                        }}
                                                        className="rounded-md p-1.5 text-[#B42318] transition-colors hover:bg-red-50"
                                                        title="Hapus Role"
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
                    links={roles.links}
                    ariaLabel="Navigasi halaman daftar role"
                />
            </div>
        </AdminLayout>
    );
}
