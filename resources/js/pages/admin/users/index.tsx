import AdminLayout from '@/layouts/admin-layout';
import {
    FilterBar,
    FilterField,
    FilterSearchField,
    FilterSelect,
} from '@/components/filter-bar';
import { Head, Link, router } from '@inertiajs/react';
import { PlusCircle, Trash2, Edit3 } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import { TablePagination } from '@/components/table-pagination';
import { TableSummary } from '@/components/table-summary';
import type { PaginationLink } from '@/components/table-pagination';

type UserItem = {
    id: number;
    name: string;
    email: string;
    roles: { id: number; name: string }[];
};

type RoleItem = { id: number; name: string };

type Props = {
    users: {
        data: UserItem[];
        links: PaginationLink[];
        total: number;
        from: number;
        to: number;
    };
    filters: {
        keyword?: string;
        role?: string;
    };
    roles: RoleItem[];
};

export default function UserIndex({ users, filters = {}, roles }: Props) {
    const [keyword, setKeyword] = useState(filters.keyword || '');
    const [roleFilter, setRoleFilter] = useState(filters.role || '');
    const confirm = useConfirm({
        title: 'Hapus Pengguna',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    const handleSearch = (e: FormEvent) => {
        e.preventDefault();
        router.get(
            '/admin/users',
            {
                keyword: keyword || undefined,
                role: roleFilter || undefined,
            },
            { preserveState: true },
        );
    };

    const handleReset = () => {
        setKeyword('');
        setRoleFilter('');
        router.get('/admin/users');
    };

    const filterSources = [filters.keyword, filters.role];
    const activeFilterCount = filterSources.filter(Boolean).length;
    const hasActiveFilters = filterSources.some(Boolean);

    return (
        <AdminLayout
            title="Manajemen Pengguna"
            headerAction={
                <Link
                    href="/admin/users/create"
                    className="inline-flex items-center gap-1.5 rounded-lg bg-[#174A8B] px-3.5 py-1.5 text-xs font-semibold text-white shadow-xs transition-colors hover:bg-[#123B70] sm:text-sm"
                >
                    <PlusCircle className="h-4 w-4" />
                    <span>Tambah Pengguna</span>
                </Link>
            }
        >
            <Head title="Manajemen Pengguna" />

            {/* Filter & Search Bar */}
            <FilterBar
                title="Filter & Pencarian Pengguna"
                onSubmit={handleSearch}
                onReset={handleReset}
                activeCount={activeFilterCount}
                gridClass="grid grid-cols-1 gap-x-3 gap-y-4 sm:grid-cols-2"
            >
                <FilterSearchField
                    label="Cari Nama atau Email"
                    id="search-keyword"
                    value={keyword}
                    onChange={setKeyword}
                    placeholder="Nama atau email pengguna..."
                />

                <FilterField label="Role" htmlFor="filter-role">
                    <FilterSelect
                        id="filter-role"
                        value={roleFilter}
                        onChange={(e) => setRoleFilter(e.target.value)}
                    >
                        <option value="">Semua Role</option>
                        {roles.map((r) => (
                            <option key={r.id} value={r.name}>
                                {r.name}
                            </option>
                        ))}
                    </FilterSelect>
                </FilterField>
            </FilterBar>

            {/* User Table */}
            <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs">
                <TableSummary
                    from={users.from}
                    to={users.to}
                    total={users.total}
                    itemLabel="pengguna"
                />

                {users.data.length === 0 ? (
                    <div className="p-12 text-center text-[#526174]">
                        <Trash2 className="mx-auto mb-3 h-12 w-12 text-gray-300" />
                        <h3 className="text-sm font-semibold text-[#172B4D]">
                            Belum ada pengguna yang sesuai
                        </h3>
                        <p className="mx-auto mt-1 max-w-sm text-xs">
                            Tidak ditemukan pengguna dengan parameter filter
                            yang Anda pilih.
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
                                    <th className="px-4 py-3">Nama</th>
                                    <th className="px-4 py-3">Email</th>
                                    <th className="px-4 py-3">Role</th>
                                    <th className="px-4 py-3 text-right">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]/70">
                                {users.data.map((user) => (
                                    <tr
                                        key={user.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3.5 font-medium whitespace-nowrap text-[#172B4D]">
                                            {user.name}
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap text-[#526174]">
                                            {user.email}
                                        </td>
                                        <td className="px-4 py-3.5 whitespace-nowrap">
                                            {user.roles.length > 0 ? (
                                                <span className="inline-flex items-center gap-1 rounded-full bg-[#E8F1FC] px-2 py-0.5 text-[10px] font-semibold text-[#174A8B]">
                                                    {user.roles
                                                        .map((r) => r.name)
                                                        .join(', ')}
                                                </span>
                                            ) : (
                                                <span className="text-[10px] text-gray-400 italic">
                                                    Tanpa role
                                                </span>
                                            )}
                                        </td>
                                        <td className="px-4 py-3.5 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1.5">
                                                <Link
                                                    href={`/admin/users/${user.id}/edit`}
                                                    className="rounded-md p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Edit Pengguna"
                                                >
                                                    <Edit3 className="h-4 w-4" />
                                                </Link>
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        confirm(
                                                            `Pengguna "${user.name}" akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
                                                        ).then((confirmed) => {
                                                            if (confirmed) {
                                                                router.delete(
                                                                    `/admin/users/${user.id}`,
                                                                );
                                                            }
                                                        });
                                                    }}
                                                    className="rounded-md p-1.5 text-[#B42318] transition-colors hover:bg-red-50"
                                                    title="Hapus Pengguna"
                                                >
                                                    <Trash2 className="h-4 w-4" />
                                                </button>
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
                    links={users.links}
                    ariaLabel="Navigasi halaman daftar pengguna"
                />
            </div>
        </AdminLayout>
    );
}
