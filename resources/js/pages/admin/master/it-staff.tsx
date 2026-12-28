import AdminLayout from '@/layouts/admin-layout';
import { Head, router, useForm } from '@inertiajs/react';
import {
    AlertCircle,
    CheckCircle2,
    Edit2,
    Plus,
    Trash2,
    UserCog,
    X,
    Users,
    UserCheck,
    AlertTriangle,
} from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import { toast } from 'sonner';

type Staff = {
    id: number;
    name: string;
    email?: string | null;
    phone?: string | null;
    is_active: boolean;
    total_tickets_count: number;
    active_tickets_count: number;
    availability_status: 'available' | 'on_duty' | 'full_load';
};

type Props = {
    staff: Staff[];
};

const getAvailabilityLabel = (status: Staff['availability_status']): string => {
    switch (status) {
        case 'available':
            return 'Tersedia';
        case 'on_duty':
            return 'Menangani Tiket';
        case 'full_load':
            return 'Beban Penuh';
    }
};

const getAvailabilityStyle = (status: Staff['availability_status']) => {
    switch (status) {
        case 'available':
            return {
                className: 'text-[#176B50] bg-[#E4F4EE]',
                dotClassName: 'bg-[#176B50]',
            };
        case 'on_duty':
            return {
                className: 'text-[#8B5700] bg-[#FDF0D8]',
                dotClassName: 'bg-[#8B5700]',
            };
        case 'full_load':
            return {
                className: 'text-[#B42318] bg-[#FEECEB]',
                dotClassName: 'bg-[#B42318]',
            };
    }
};

const getAvailabilityIcon = (status: Staff['availability_status']) => {
    switch (status) {
        case 'available':
            return <UserCheck className="h-3.5 w-3.5" />;
        case 'on_duty':
            return <Users className="h-3.5 w-3.5" />;
        case 'full_load':
            return <AlertTriangle className="h-3.5 w-3.5" />;
    }
};

export default function MasterItStaff({ staff }: Props) {
    const [editingStaff, setEditingStaff] = useState<Staff | null>(null);
    const confirm = useConfirm({
        title: 'Hapus Anggota IT',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    // Form Tambah
    const createForm = useForm({
        name: '',
        email: '',
        phone: '',
    });

    // Form Edit
    const editForm = useForm({
        name: '',
        email: '',
        phone: '',
        is_active: true,
    });

    const handleCreate = (e: FormEvent) => {
        e.preventDefault();
        createForm.post('/admin/master/it-staff', {
            onSuccess: () => createForm.reset(),
        });
    };

    const startEdit = (s: Staff) => {
        setEditingStaff(s);
        editForm.setData({
            name: s.name,
            email: s.email || '',
            phone: s.phone || '',
            is_active: s.is_active,
        });
    };

    const handleUpdate = (e: FormEvent) => {
        e.preventDefault();
        if (!editingStaff) return;
        editForm.put(`/admin/master/it-staff/${editingStaff.id}`, {
            onSuccess: () => setEditingStaff(null),
        });
    };

    const handleDelete = async (s: Staff) => {
        if (s.total_tickets_count > 0) {
            toast.error(`Anggota IT ${s.name} tidak dapat dihapus`, {
                description: `Anggota ini sudah menangani ${s.total_tickets_count} tiket.`,
            });
            return;
        }

        if (
            await confirm(
                `Anggota IT '${s.name}' akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
            )
        ) {
            router.delete(`/admin/master/it-staff/${s.id}`);
        }
    };

    return (
        <AdminLayout title="Master Data Anggota IT (PIC)">
            <Head title="Kelola Anggota IT (PIC)" />

            <div className="grid grid-cols-1 gap-6 lg:h-[calc(100dvh-7rem)] lg:min-h-0 lg:grid-cols-3">
                {/* Form Tambah Anggota IT (1 Col) */}
                <div className="h-fit rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs lg:h-full lg:min-h-0 lg:overflow-y-auto">
                    <div className="mb-4 flex items-center gap-2 border-b border-[#D9E0E8] pb-3">
                        <UserCog className="h-4 w-4 text-[#174A8B]" />
                        <h2 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Tambah Anggota IT Baru
                        </h2>
                    </div>

                    <form onSubmit={handleCreate} className="space-y-4">
                        <div className="space-y-1">
                            <label
                                htmlFor="create-staff-name"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Nama Lengkap{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="create-staff-name"
                                type="text"
                                required
                                value={createForm.data.name}
                                onChange={(e) =>
                                    createForm.setData('name', e.target.value)
                                }
                                placeholder="Contoh: Budi Santoso"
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
                                htmlFor="create-staff-phone"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Telepon (Opsional)
                            </label>
                            <input
                                id="create-staff-phone"
                                type="text"
                                value={createForm.data.phone}
                                onChange={(e) =>
                                    createForm.setData('phone', e.target.value)
                                }
                                placeholder="Contoh: 0812-3456-7890"
                                className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                            {createForm.errors.phone && (
                                <p className="text-xs text-[#B42318]">
                                    {createForm.errors.phone}
                                </p>
                            )}
                        </div>

                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-2 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70] disabled:opacity-50"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            <span>Simpan Anggota IT</span>
                        </button>
                    </form>
                </div>

                {/* Tabel Anggota IT (2 Cols) */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs lg:col-span-2 lg:flex lg:h-full lg:min-h-0 lg:flex-col">
                    <div className="flex shrink-0 items-center justify-between border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
                        <span className="font-semibold text-[#172B4D]">
                            Daftar Anggota IT ({staff.length})
                        </span>
                    </div>

                    <div className="overflow-x-auto rounded-b-xl lg:min-h-0 lg:flex-1 lg:overflow-y-auto">
                        <table className="w-full text-left text-xs">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-2.5">Nama</th>
                                    <th className="px-4 py-2.5">Telepon</th>
                                    <th className="px-4 py-2.5">
                                        Status Keaktifan
                                    </th>
                                    <th className="px-4 py-2.5">
                                        Ketersediaan
                                    </th>
                                    <th className="px-4 py-2.5 text-center">
                                        Total Tiket
                                    </th>
                                    <th className="px-4 py-2.5 text-center">
                                        Tiket Aktif
                                    </th>
                                    <th className="px-4 py-2.5 text-right">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]">
                                {staff.map((s) => (
                                    <tr
                                        key={s.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3 font-bold text-[#172B4D]">
                                            {s.name}
                                        </td>
                                        <td className="px-4 py-3 text-[#526174]">
                                            {s.phone || '-'}
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            {s.is_active ? (
                                                <span className="inline-flex items-center gap-1 rounded bg-[#E4F4EE] px-2 py-0.5 text-[11px] font-semibold text-[#176B50]">
                                                    Aktif
                                                </span>
                                            ) : (
                                                <span className="inline-flex items-center gap-1 rounded bg-gray-100 px-2 py-0.5 text-[11px] font-semibold text-gray-500">
                                                    Nonaktif
                                                </span>
                                            )}
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            {(() => {
                                                const style =
                                                    getAvailabilityStyle(
                                                        s.availability_status,
                                                    );
                                                const label =
                                                    getAvailabilityLabel(
                                                        s.availability_status,
                                                    );
                                                const icon =
                                                    getAvailabilityIcon(
                                                        s.availability_status,
                                                    );
                                                return (
                                                    <span
                                                        className={`inline-flex items-center gap-1 rounded px-2 py-0.5 text-[11px] font-semibold ${style.className}`}
                                                    >
                                                        <span
                                                            className={`h-2 w-2 rounded-full ${style.dotClassName}`}
                                                        />
                                                        {label}
                                                    </span>
                                                );
                                            })()}
                                        </td>
                                        <td className="px-4 py-3 text-center font-semibold text-[#174A8B]">
                                            {s.total_tickets_count}
                                        </td>
                                        <td className="px-4 py-3 text-center font-semibold text-[#8B5700]">
                                            {s.active_tickets_count}
                                        </td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => startEdit(s)}
                                                    className="rounded p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Edit Anggota IT"
                                                >
                                                    <Edit2 className="h-3.5 w-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    disabled={
                                                        s.total_tickets_count >
                                                        0
                                                    }
                                                    onClick={() =>
                                                        handleDelete(s)
                                                    }
                                                    className={`rounded p-1.5 transition-colors ${
                                                        s.total_tickets_count >
                                                        0
                                                            ? 'cursor-not-allowed text-gray-300'
                                                            : 'text-[#B42318] hover:bg-red-50'
                                                    }`}
                                                    title={
                                                        s.total_tickets_count >
                                                        0
                                                            ? 'Tidak dapat dihapus karena sudah memiliki tiket'
                                                            : 'Hapus Anggota IT'
                                                    }
                                                >
                                                    <Trash2 className="h-3.5 w-3.5" />
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>

            {/* Modal Edit Anggota IT */}
            {editingStaff && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
                    <div className="w-full max-w-md rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xl">
                        <div className="mb-4 flex items-center justify-between border-b border-[#D9E0E8] pb-3">
                            <h3 className="text-sm font-bold text-[#172B4D]">
                                Edit Anggota IT: {editingStaff.name}
                            </h3>
                            <button
                                type="button"
                                onClick={() => setEditingStaff(null)}
                                className="text-gray-400 hover:text-gray-700"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>

                        <form onSubmit={handleUpdate} className="space-y-4">
                            <div className="space-y-1">
                                <label className="block text-xs font-semibold text-[#172B4D]">
                                    Nama Lengkap
                                </label>
                                <input
                                    type="text"
                                    required
                                    value={editForm.data.name}
                                    onChange={(e) =>
                                        editForm.setData('name', e.target.value)
                                    }
                                    className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                                />
                            </div>

                            <div className="space-y-1">
                                <label className="block text-xs font-semibold text-[#172B4D]">
                                    Telepon
                                </label>
                                <input
                                    type="text"
                                    value={editForm.data.phone}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'phone',
                                            e.target.value,
                                        )
                                    }
                                    className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                                />
                            </div>

                            <div className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    id="edit-is_active"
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
                                    htmlFor="edit-is_active"
                                    className="text-xs font-medium text-[#172B4D]"
                                >
                                    Aktif (dapat dipilih sebagai PIC di formulir
                                    tiket)
                                </label>
                            </div>

                            <div className="flex items-center justify-end gap-2 border-t border-[#D9E0E8] pt-3">
                                <button
                                    type="button"
                                    onClick={() => setEditingStaff(null)}
                                    className="rounded-lg px-3 py-1.5 text-xs text-[#526174] hover:bg-gray-100"
                                >
                                    Batal
                                </button>
                                <button
                                    type="submit"
                                    disabled={editForm.processing}
                                    className="rounded-lg bg-[#174A8B] px-4 py-1.5 text-xs font-semibold text-white hover:bg-[#123B70]"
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
