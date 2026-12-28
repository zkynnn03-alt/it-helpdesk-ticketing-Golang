import AdminLayout from '@/layouts/admin-layout';
import { Head, router, useForm } from '@inertiajs/react';
import { AlertCircle, Building, Edit2, Plus, Trash2, X } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import { InfoTooltip } from '@/components/info-tooltip';
import { toast } from 'sonner';

type Department = {
    id: number;
    name: string;
    code?: string | null;
    description?: string | null;
    is_active: boolean;
    tickets_count: number;
};

type Props = {
    departments: Department[];
};

export default function MasterDepartments({ departments }: Props) {
    const [editingDepartment, setEditingDepartment] =
        useState<Department | null>(null);
    const confirm = useConfirm({
        title: 'Hapus Departemen',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    // Form Tambah
    const createForm = useForm({
        name: '',
        code: '',
        description: '',
    });

    // Form Edit
    const editForm = useForm({
        name: '',
        code: '',
        description: '',
        is_active: true,
    });

    const handleCreate = (e: FormEvent) => {
        e.preventDefault();
        createForm.post('/admin/master/departemen', {
            onSuccess: () => createForm.reset(),
        });
    };

    const startEdit = (dept: Department) => {
        setEditingDepartment(dept);
        editForm.setData({
            name: dept.name,
            code: dept.code || '',
            description: dept.description || '',
            is_active: dept.is_active,
        });
    };

    const handleUpdate = (e: FormEvent) => {
        e.preventDefault();
        if (!editingDepartment) return;
        editForm.put(`/admin/master/departemen/${editingDepartment.id}`, {
            onSuccess: () => setEditingDepartment(null),
        });
    };

    const handleDelete = async (dept: Department) => {
        if (dept.tickets_count > 0) {
            toast.error(`Departemen ${dept.name} tidak dapat dihapus`, {
                description: `Departemen ini masih digunakan oleh ${dept.tickets_count} tiket.`,
            });
            return;
        }

        if (
            await confirm(
                `Departemen '${dept.name}' akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
            )
        ) {
            router.delete(`/admin/master/departemen/${dept.id}`);
        }
    };

    return (
        <AdminLayout title="Master Data Departemen">
            <Head title="Kelola Departemen" />

            <div className="grid grid-cols-1 gap-6 lg:h-[calc(100dvh-7rem)] lg:min-h-0 lg:grid-cols-3">
                {/* Form Tambah Departemen (1 Col) */}
                <div className="h-fit rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs lg:h-full lg:min-h-0 lg:overflow-y-auto">
                    <div className="mb-4 flex items-center gap-2 border-b border-[#D9E0E8] pb-3">
                        <Building className="h-4 w-4 text-[#174A8B]" />
                        <h2 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Tambah Departemen Baru
                        </h2>
                    </div>

                    <form onSubmit={handleCreate} className="space-y-4">
                        <div className="space-y-1">
                            <label
                                htmlFor="create-dept-name"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Nama Departemen{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="create-dept-name"
                                type="text"
                                required
                                value={createForm.data.name}
                                onChange={(e) =>
                                    createForm.setData('name', e.target.value)
                                }
                                placeholder="Contoh: Teknologi Informasi"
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
                                htmlFor="create-dept-code"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Kode Singkat (Opsional)
                            </label>
                            <input
                                id="create-dept-code"
                                type="text"
                                value={createForm.data.code}
                                onChange={(e) =>
                                    createForm.setData(
                                        'code',
                                        e.target.value.toUpperCase(),
                                    )
                                }
                                placeholder="Contoh: IT, HR, FIN"
                                className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                        </div>

                        <div className="space-y-1">
                            <label
                                htmlFor="create-dept-desc"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Deskripsi
                            </label>
                            <textarea
                                id="create-dept-desc"
                                rows={2}
                                value={createForm.data.description}
                                onChange={(e) =>
                                    createForm.setData(
                                        'description',
                                        e.target.value,
                                    )
                                }
                                placeholder="Contoh: Divisi Teknologi Informasi dan Sistem..."
                                className="w-full rounded-lg border border-[#D9E0E8] p-2.5 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-2 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70] disabled:opacity-50"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            <span>Simpan Departemen</span>
                        </button>
                    </form>
                </div>

                {/* Tabel Departemen (2 Cols) */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs lg:col-span-2 lg:flex lg:h-full lg:min-h-0 lg:flex-col">
                    <div className="flex shrink-0 items-center justify-between border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
                        <span className="font-semibold text-[#172B4D]">
                            Daftar Departemen ({departments.length})
                        </span>
                    </div>

                    <div className="overflow-x-auto rounded-b-xl lg:min-h-0 lg:flex-1 lg:overflow-y-auto">
                        <table className="w-full text-left text-xs">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-2.5">Nama</th>
                                    <th className="px-4 py-2.5">Kode</th>
                                    <th className="px-4 py-2.5">Status</th>
                                    <th className="px-4 py-2.5 text-center">
                                        Jumlah Tiket
                                    </th>
                                    <th className="px-4 py-2.5 text-right">
                                        Aksi
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#D9E0E8]">
                                {departments.map((dept) => (
                                    <tr
                                        key={dept.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3 font-bold text-[#172B4D]">
                                            <span className="inline-flex items-center gap-1.5">
                                                {dept.name}
                                                {dept.description && (
                                                    <InfoTooltip
                                                        content={
                                                            dept.description
                                                        }
                                                        ariaLabel={`Keterangan ${dept.name}`}
                                                    />
                                                )}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap text-[#526174]">
                                            {dept.code || '-'}
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            {dept.is_active ? (
                                                <span className="inline-flex items-center gap-1 rounded bg-[#E4F4EE] px-2 py-0.5 text-[11px] font-semibold text-[#176B50]">
                                                    Aktif
                                                </span>
                                            ) : (
                                                <span className="inline-flex items-center gap-1 rounded bg-gray-100 px-2 py-0.5 text-[11px] font-semibold text-gray-500">
                                                    Nonaktif
                                                </span>
                                            )}
                                        </td>
                                        <td className="px-4 py-3 text-center font-semibold text-[#174A8B]">
                                            {dept.tickets_count}
                                        </td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        startEdit(dept)
                                                    }
                                                    className="rounded p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Edit Departemen"
                                                >
                                                    <Edit2 className="h-3.5 w-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    disabled={
                                                        dept.tickets_count > 0
                                                    }
                                                    onClick={() =>
                                                        handleDelete(dept)
                                                    }
                                                    className={`rounded p-1.5 transition-colors ${
                                                        dept.tickets_count > 0
                                                            ? 'cursor-not-allowed text-gray-300'
                                                            : 'text-[#B42318] hover:bg-red-50'
                                                    }`}
                                                    title={
                                                        dept.tickets_count > 0
                                                            ? 'Tidak dapat dihapus karena sudah memiliki tiket'
                                                            : 'Hapus Departemen'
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

            {/* Modal Edit Departemen */}
            {editingDepartment && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
                    <div className="w-full max-w-md rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xl">
                        <div className="mb-4 flex items-center justify-between border-b border-[#D9E0E8] pb-3">
                            <h3 className="text-sm font-bold text-[#172B4D]">
                                Edit Departemen: {editingDepartment.name}
                            </h3>
                            <button
                                type="button"
                                onClick={() => setEditingDepartment(null)}
                                className="text-gray-400 hover:text-gray-700"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>

                        <form onSubmit={handleUpdate} className="space-y-4">
                            <div className="space-y-1">
                                <label className="block text-xs font-semibold text-[#172B4D]">
                                    Nama Departemen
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
                                    Kode Singkat
                                </label>
                                <input
                                    type="text"
                                    value={editForm.data.code}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'code',
                                            e.target.value.toUpperCase(),
                                        )
                                    }
                                    className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                                />
                            </div>

                            <div className="space-y-1">
                                <label className="block text-xs font-semibold text-[#172B4D]">
                                    Deskripsi
                                </label>
                                <textarea
                                    rows={2}
                                    value={editForm.data.description}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'description',
                                            e.target.value,
                                        )
                                    }
                                    className="w-full rounded-lg border border-[#D9E0E8] p-2.5 text-xs focus:border-[#174A8B] focus:outline-none"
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
                                    Aktif (dapat dipilih di formulir tiket)
                                </label>
                            </div>

                            <div className="flex items-center justify-end gap-2 border-t border-[#D9E0E8] pt-3">
                                <button
                                    type="button"
                                    onClick={() => setEditingDepartment(null)}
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
