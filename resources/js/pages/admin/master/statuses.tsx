import ColorField from '@/components/admin/color-field';
import { InfoTooltip } from '@/components/info-tooltip';
import StatusBadge from '@/components/ui/status-badge';
import AdminLayout from '@/layouts/admin-layout';
import { useConfirm } from '@/hooks/use-confirm';
import { Head, Link, router, useForm } from '@inertiajs/react';
import {
    CheckSquare,
    Edit2,
    Plus,
    Trash2,
    X,
} from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { toast } from 'sonner';

const DEFAULT_COLOR = '#64748B';

type Status = {
    id: number;
    name: string;
    order: number;
    color_token: string;
    color_hex?: string | null;
    is_active: boolean;
    tickets_count: number;
};

type Props = {
    statuses: Status[];
};

export default function MasterStatuses({ statuses }: Props) {
    const [editingStatus, setEditingStatus] = useState<Status | null>(null);
    const confirm = useConfirm({
        title: 'Hapus Status',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    const createForm = useForm({
        name: '',
        order: '',
        color_hex: DEFAULT_COLOR,
    });

    const editForm = useForm({
        name: '',
        order: '',
        color_hex: DEFAULT_COLOR,
        is_active: true,
    });

    const handleCreate = (e: FormEvent) => {
        e.preventDefault();
        createForm.post('/admin/master/status', {
            onSuccess: () =>
                createForm.reset('name', 'order', 'color_hex'),
        });
    };

    const startEdit = (status: Status) => {
        setEditingStatus(status);
        editForm.setData({
            name: status.name,
            order: status.order.toString(),
            color_hex: status.color_hex ?? DEFAULT_COLOR,
            is_active: status.is_active,
        });
        editForm.clearErrors();
    };

    const handleUpdate = (e: FormEvent) => {
        e.preventDefault();
        if (!editingStatus) {
            return;
        }
        editForm.put(`/admin/master/status/${editingStatus.id}`, {
            onSuccess: () => setEditingStatus(null),
        });
    };

    const handleDelete = async (status: Status) => {
        if (status.tickets_count > 0) {
            toast.error(`Status ${status.name} tidak dapat dihapus`, {
                description: `Status ini masih digunakan oleh ${status.tickets_count} tiket.`,
            });
            return;
        }

        if (
            await confirm(
                `Status '${status.name}' akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
            )
        ) {
            router.delete(`/admin/master/status/${status.id}`);
        }
    };

    return (
        <AdminLayout title="Master Data Alur Status Tiket">
            <Head title="Kelola Status Tiket" />

            <div className="grid grid-cols-1 gap-6 lg:h-[calc(100dvh-7rem)] lg:min-h-0 lg:grid-cols-3">
                {/* Form Tambah (1 Col) */}
                <div className="h-fit rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs lg:h-full lg:min-h-0 lg:overflow-y-auto">
                    <div className="mb-4 flex items-center gap-2 border-b border-[#D9E0E8] pb-3">
                        <CheckSquare className="h-4 w-4 text-[#174A8B]" />
                        <h2 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Tambah Status Baru
                        </h2>
                    </div>

                    <form onSubmit={handleCreate} className="space-y-4">
                        <div className="space-y-1">
                            <label
                                htmlFor="create-status-name"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Nama Status{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="create-status-name"
                                type="text"
                                required
                                maxLength={50}
                                value={createForm.data.name}
                                onChange={(e) =>
                                    createForm.setData('name', e.target.value)
                                }
                                placeholder="Contoh: Menunggu Vendor"
                                className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                            {createForm.errors.name && (
                                <p className="text-xs text-[#B42318]">
                                    {createForm.errors.name}
                                </p>
                            )}
                        </div>

                        <div className="space-y-1">
                            <label
                                htmlFor="create-status-order"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Urutan Tampil{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="create-status-order"
                                type="number"
                                min={1}
                                max={100}
                                required
                                value={createForm.data.order}
                                onChange={(e) =>
                                    createForm.setData('order', e.target.value)
                                }
                                placeholder="Contoh: 5"
                                className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                            {createForm.errors.order && (
                                <p className="text-xs text-[#B42318]">
                                    {createForm.errors.order}
                                </p>
                            )}
                        </div>

                        <ColorField
                            id="create-status-color"
                            label="Warna Badge"
                            value={createForm.data.color_hex}
                            onChange={(value) =>
                                createForm.setData('color_hex', value)
                            }
                            error={createForm.errors.color_hex}
                            hint="Warna dipakai pada badge status di seluruh halaman."
                        />

                        <div className="rounded-lg border border-[#D9E0E8] bg-[#F8FAFC] px-3 py-2.5">
                            <p className="mb-1.5 text-[10px] font-semibold tracking-wider text-[#526174] uppercase">
                                Pratinjau Badge
                            </p>
                            <StatusBadge
                                name={createForm.data.name || 'Status Baru'}
                                colorHex={createForm.data.color_hex}
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-2 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70] disabled:opacity-50"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            <span>Simpan Status</span>
                        </button>
                    </form>
                </div>

                {/* Tabel Status (2 Cols) */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs lg:col-span-2 lg:flex lg:h-full lg:min-h-0 lg:flex-col">
                    <div className="flex shrink-0 items-center justify-between border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
                        <span className="flex items-center gap-1.5 font-semibold text-[#172B4D]">
                            Daftar Status ({statuses.length})
                            <InfoTooltip
                                content="Semua status dapat diganti nama, dinonaktifkan, atau dihapus. Status hanya dapat dihapus jika belum dipakai oleh tiket."
                                ariaLabel="Keterangan pengelolaan status"
                            />
                        </span>
                    </div>

                    <div className="overflow-x-auto rounded-b-xl lg:min-h-0 lg:flex-1 lg:overflow-y-auto">
                        <table className="w-full text-left text-xs">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-2.5">Urutan</th>
                                    <th className="px-4 py-2.5">
                                        Nama & Badge
                                    </th>
                                    <th className="px-4 py-2.5">Warna</th>
                                    <th className="px-4 py-2.5 text-center">
                                        Jumlah Tiket
                                    </th>
                                    <th className="px-4 py-2.5 text-right">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]">
                                {statuses.map((status) => {
                                    return (
                                        <tr
                                            key={status.id}
                                            className="transition-colors hover:bg-slate-50"
                                        >
                                            <td className="px-4 py-3 font-mono font-bold text-[#174A8B]">
                                                {status.order}
                                            </td>
                                            <td className="px-4 py-3 font-semibold text-[#172B4D]">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <StatusBadge
                                                        name={status.name}
                                                        colorHex={
                                                            status.color_hex
                                                        }
                                                        colorToken={
                                                            status.color_token
                                                        }
                                                    />
                                                    {!status.is_active && (
                                                        <span className="rounded-full bg-gray-100 px-2 py-0.5 text-[10px] font-semibold text-[#526174]">
                                                            Nonaktif
                                                        </span>
                                                    )}
                                                </div>
                                            </td>
                                            <td className="px-4 py-3">
                                                <div className="inline-flex items-center gap-2 font-mono text-[#526174]">
                                                    <span
                                                        aria-hidden
                                                        className="h-3 w-3 rounded-full border border-black/10"
                                                        style={{
                                                            backgroundColor:
                                                                status.color_hex ??
                                                                DEFAULT_COLOR,
                                                        }}
                                                    />
                                                    {status.color_hex ?? '-'}
                                                </div>
                                            </td>
                                            <td className="px-4 py-3 text-center font-semibold text-[#174A8B]">
                                                <Link
                                                    href={`/admin/tiket?status_id=${status.id}`}
                                                    title={`Lihat ${status.tickets_count} tiket dengan status ${status.name}`}
                                                    className="rounded px-1.5 py-0.5 transition-colors hover:bg-[#E8F1FC] hover:text-[#123B70]"
                                                >
                                                    {status.tickets_count}
                                                </Link>
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap">
                                                <div className="flex items-center justify-end gap-1">
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            startEdit(status)
                                                        }
                                                        aria-label={`Edit status ${status.name}`}
                                                        className="rounded p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    >
                                                        <Edit2 className="h-3.5 w-3.5" />
                                                    </button>
                                                    <button
                                                        type="button"
                                                        disabled={
                                                            status.tickets_count >
                                                            0
                                                        }
                                                        onClick={() =>
                                                            handleDelete(status)
                                                        }
                                                        aria-label={`Hapus status ${status.name}`}
                                                        title={
                                                            status.tickets_count >
                                                            0
                                                                ? 'Tidak dapat dihapus karena sudah dipakai tiket'
                                                                : 'Hapus Status'
                                                        }
                                                        className={`rounded p-1.5 transition-colors ${
                                                            status.tickets_count >
                                                            0
                                                                ? 'cursor-not-allowed text-gray-300'
                                                                : 'text-[#B42318] hover:bg-red-50'
                                                        }`}
                                                    >
                                                        <Trash2 className="h-3.5 w-3.5" />
                                                    </button>
                                                </div>
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>

            {/* Modal Edit Status */}
            {editingStatus && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
                    <div className="w-full max-w-md rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xl">
                        <div className="mb-4 flex items-center justify-between border-b border-[#D9E0E8] pb-3">
                            <h3 className="text-sm font-bold text-[#172B4D]">
                                Edit Status: {editingStatus.name}
                            </h3>
                            <button
                                type="button"
                                onClick={() => setEditingStatus(null)}
                                className="text-gray-400 hover:text-gray-700"
                                aria-label="Tutup"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>

                        <form onSubmit={handleUpdate} className="space-y-4">
                            <div className="space-y-1">
                                <label
                                    htmlFor="edit-status-name"
                                    className="flex items-center gap-1 text-xs font-semibold text-[#172B4D]"
                                >
                                    Nama
                                    <InfoTooltip
                                        content="Nama status dapat diubah kapan saja. Perubahan langsung berlaku di seluruh halaman tanpa mengubah alur tiket."
                                        ariaLabel="Keterangan nama status"
                                    />
                                </label>
                                <input
                                    id="edit-status-name"
                                    type="text"
                                    required
                                    maxLength={50}
                                    value={editForm.data.name}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'name',
                                            e.target.value,
                                        )
                                    }
                                    className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                                />
                                {editForm.errors.name && (
                                    <p className="text-xs text-[#B42318]">
                                        {editForm.errors.name}
                                    </p>
                                )}
                            </div>

                            <div className="space-y-1">
                                <label
                                    htmlFor="edit-status-order"
                                    className="block text-xs font-semibold text-[#172B4D]"
                                >
                                    Urutan Tampil
                                </label>
                                <input
                                    id="edit-status-order"
                                    type="number"
                                    min={1}
                                    max={100}
                                    required
                                    value={editForm.data.order}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'order',
                                            e.target.value,
                                        )
                                    }
                                    className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                                />
                                {editForm.errors.order && (
                                    <p className="text-xs text-[#B42318]">
                                        {editForm.errors.order}
                                    </p>
                                )}
                            </div>

                            <ColorField
                                id="edit-status-color"
                                label="Warna Badge"
                                value={editForm.data.color_hex}
                                onChange={(value) =>
                                    editForm.setData('color_hex', value)
                                }
                                error={editForm.errors.color_hex}
                            />

                            <div className="rounded-lg border border-[#D9E0E8] bg-[#F8FAFC] px-3 py-2.5">
                                <p className="mb-1.5 text-[10px] font-semibold tracking-wider text-[#526174] uppercase">
                                    Pratinjau Badge
                                </p>
                                <StatusBadge
                                    name={editForm.data.name}
                                    colorHex={editForm.data.color_hex}
                                />
                            </div>

                            <div className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    id="edit-status-active"
                                    checked={editForm.data.is_active}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'is_active',
                                            e.target.checked,
                                        )
                                    }
                                    className="rounded border-[#D9E0E8] text-[#174A8B] focus:ring-[#174A8B]"
                                />
                                <label
                                    htmlFor="edit-status-active"
                                    className="flex items-center gap-1 text-xs font-medium text-[#172B4D]"
                                >
                                    Aktif (tampil di pilihan status tiket)
                                    <InfoTooltip
                                        content="Status nonaktif tidak muncul di pilihan status tiket, tetapi data tiket lama yang memakainya tetap aman."
                                        ariaLabel="Keterangan status aktif"
                                    />
                                </label>
                            </div>

                            <div className="flex items-center justify-end gap-2 border-t border-[#D9E0E8] pt-3">
                                <button
                                    type="button"
                                    onClick={() => setEditingStatus(null)}
                                    className="rounded-lg px-3 py-1.5 text-xs text-[#526174] hover:bg-gray-100"
                                >
                                    Batal
                                </button>
                                <button
                                    type="submit"
                                    disabled={editForm.processing}
                                    className="rounded-lg bg-[#174A8B] px-4 py-1.5 text-xs font-semibold text-white hover:bg-[#123B70] disabled:opacity-50"
                                >
                                    Simpan Perubahan
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </AdminLayout>
    );
}
