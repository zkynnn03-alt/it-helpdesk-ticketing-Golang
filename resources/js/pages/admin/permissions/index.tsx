import AdminLayout from '@/layouts/admin-layout';
import { InfoTooltip } from '@/components/info-tooltip';
import { TablePagination } from '@/components/table-pagination';
import { TableSummary } from '@/components/table-summary';
import { Head } from '@inertiajs/react';
import { ShieldCheck } from 'lucide-react';
import type { PaginationLink } from '@/components/table-pagination';

type PermissionItem = { id: number; name: string };

type Props = {
    permissions: {
        data: PermissionItem[];
        links: PaginationLink[];
        total: number;
        from: number;
        to: number;
    };
};

export default function PermissionIndex({ permissions }: Props) {
    return (
        <AdminLayout title="Daftar Izin (Permission)">
            <Head title="Daftar Izin" />

            <div className="mb-6">
                <ShieldCheck className="mr-2 h-6 w-6 text-[#174A8B]" />
                <h1 className="inline text-xl font-bold tracking-tight text-[#172B4D]">
                    Daftar Izin (Permission)
                </h1>
                <p className="mt-1 inline-flex items-center gap-1 text-xs text-[#526174]">
                    Daftar semua izin yang tersedia di sistem.
                    <InfoTooltip
                        content="Izin dikelola melalui Manajemen Role — beri atau cabut izin pada role tertentu dari halaman tersebut."
                        ariaLabel="Keterangan daftar izin"
                    />
                </p>
            </div>

            {/* Permission Table */}
            <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs">
                <TableSummary
                    from={permissions.from}
                    to={permissions.to}
                    total={permissions.total}
                    itemLabel="izin"
                />

                {permissions.data.length === 0 ? (
                    <div className="p-12 text-center text-[#526174]">
                        <ShieldCheck className="mx-auto mb-3 h-12 w-12 text-gray-300" />
                        <h3 className="text-sm font-semibold text-[#172B4D]">
                            Belum ada izin
                        </h3>
                        <p className="mx-auto mt-1 max-w-sm text-xs">
                            Tidak ditemukan izin dalam sistem.
                        </p>
                    </div>
                ) : (
                    <div className="overflow-hidden overflow-x-auto rounded-b-xl lg:overflow-visible">
                        <table className="w-full text-left text-xs sm:text-sm">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold tracking-wider text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-3">No</th>
                                    <th className="px-4 py-3">Nama Izin</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]/70">
                                {permissions.data.map((perm, idx) => (
                                    <tr
                                        key={perm.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3.5 whitespace-nowrap text-[#526174]">
                                            {permissions.from
                                                ? permissions.from + idx
                                                : idx + 1}
                                        </td>
                                        <td className="px-4 py-3.5 font-medium whitespace-nowrap text-[#172B4D]">
                                            {perm.name}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                {/* Pagination */}
                <TablePagination
                    links={permissions.links}
                    ariaLabel="Navigasi halaman daftar izin"
                />
            </div>
        </AdminLayout>
    );
}
