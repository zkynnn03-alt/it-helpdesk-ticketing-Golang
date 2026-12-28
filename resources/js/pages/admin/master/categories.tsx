import AdminLayout from '@/layouts/admin-layout';
import { Head, router, useForm } from '@inertiajs/react';
import {
    AlertCircle,
    CheckCircle2,
    Edit2,
    FolderKanban,
    Plus,
    Trash2,
    X,
} from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import { InfoTooltip } from '@/components/info-tooltip';
import { toast } from 'sonner';

type Category = {
    id: number;
    name: string;
    description?: string | null;
    is_active: boolean;
    tickets_count: number;
};

type Props = {
    categories: Category[];
};

export default function MasterCategories({ categories }: Props) {
    const [editingCategory, setEditingCategory] = useState<Category | null>(
        null,
    );
    const confirm = useConfirm({
        title: 'Hapus Kategori',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    // Form Tambah
    const createForm = useForm({
        name: '',
        description: '',
    });

    // Form Edit
    const editForm = useForm({
        name: '',
        description: '',
        is_active: true,
    });

    const handleCreate = (e: FormEvent) => {
        e.preventDefault();
        createForm.post('/admin/master/kategori', {
            onSuccess: () => createForm.reset(),
        });
    };

    const startEdit = (cat: Category) => {
        setEditingCategory(cat);
        editForm.setData({
            name: cat.name,
            description: cat.description || '',
            is_active: cat.is_active,
        });
    };

    const handleUpdate = (e: FormEvent) => {
        e.preventDefault();
        if (!editingCategory) return;
        editForm.put(`/admin/master/kategori/${editingCategory.id}`, {
            onSuccess: () => setEditingCategory(null),
        });
    };

    const handleDelete = async (cat: Category) => {
        if (cat.tickets_count > 0) {
            toast.error(`Kategori ${cat.name} tidak dapat dihapus`, {
                description: `Kategori ini masih digunakan oleh ${cat.tickets_count} tiket.`,
            });
            return;
        }

        if (
            await confirm(
                `Kategori '${cat.name}' akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
            )
        ) {
            router.delete(`/admin/master/kategori/${cat.id}`);
        }
    };

    return (
        <AdminLayout title="Master Data Kategori Kendala">
            <Head title="Kelola Kategori Kendala" />

            <div className="grid grid-cols-1 gap-6 lg:h-[calc(100dvh-7rem)] lg:min-h-0 lg:grid-cols-3">
                {/* Form Tambah Kategori (1 Col) */}
                <div className="h-fit rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs lg:h-full lg:min-h-0 lg:overflow-y-auto">
                    <div className="mb-4 flex items-center gap-2 border-b border-[#D9E0E8] pb-3">
                        <FolderKanban className="h-4 w-4 text-[#174A8B]" />
                        <h2 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Tambah Kategori Baru
                        </h2>
                    </div>

                    <form onSubmit={handleCreate} className="space-y-4">
                        <div className="space-y-1">
                            <label
                                htmlFor="create-cat-name"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Nama Kategori{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="create-cat-name"
                                type="text"
                                required
                                value={createForm.data.name}
                                onChange={(e) =>
                                    createForm.setData(
                                        'name',
                                        e.target.value.toUpperCase(),
                                    )
                                }
                                placeholder="Contoh: PRINTER & SCANNER"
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
                                htmlFor="create-cat-desc"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Deskripsi Cakupan
                            </label>
                            <textarea
                                id="create-cat-desc"
                                rows={2}
                                value={createForm.data.description}
                                onChange={(e) =>
                                    createForm.setData(
                                        'description',
                                        e.target.value,
                                    )
                                }
                                placeholder="Contoh: Masalah tinta, paper jam, sharing printer..."
                                className="w-full rounded-lg border border-[#D9E0E8] p-2.5 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-2 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70] disabled:opacity-50"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            <span>Simpan Kategori</span>
                        </button>
                    </form>
                </div>

                {/* Tabel Kategori (2 Cols) */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs lg:col-span-2 lg:flex lg:h-full lg:min-h-0 lg:flex-col">
                    <div className="flex shrink-0 items-center justify-between border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
                        <span className="font-semibold text-[#172B4D]">
                            Daftar Kategori ({categories.length})
                        </span>
                    </div>

                    <div className="overflow-x-auto rounded-b-xl lg:min-h-0 lg:flex-1 lg:overflow-y-auto">
                        <table className="w-full text-left text-xs">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-2.5">Nama</th>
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
                                {categories.map((cat) => (
                                    <tr
                                        key={cat.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3 font-bold text-[#172B4D]">
                                            <span className="inline-flex items-center gap-1.5">
                                                {cat.name}
                                                {cat.description && (
                                                    <InfoTooltip
                                                        content={
                                                            cat.description
                                                        }
                                                        ariaLabel={`Keterangan ${cat.name}`}
                                                    />
                                                )}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            {cat.is_active ? (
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
                                            {cat.tickets_count}
                                        </td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        startEdit(cat)
                                                    }
                                                    className="rounded p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                    title="Edit Kategori"
                                                >
                                                    <Edit2 className="h-3.5 w-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    disabled={
                                                        cat.tickets_count > 0
                                                    }
                                                    onClick={() =>
                                                        handleDelete(cat)
                                                    }
                                                    className={`rounded p-1.5 transition-colors ${
                                                        cat.tickets_count > 0
                                                            ? 'cursor-not-allowed text-gray-300'
                                                            : 'text-[#B42318] hover:bg-red-50'
                                                    }`}
                                                    title={
                                                        cat.tickets_count > 0
                                                            ? 'Tidak dapat dihapus karena sudah memiliki tiket'
                                                            : 'Hapus Kategori'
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

            {/* Modal Edit Kategori */}
            {editingCategory && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
                    <div className="w-full max-w-md rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xl">
                        <div className="mb-4 flex items-center justify-between border-b border-[#D9E0E8] pb-3">
                            <h3 className="text-sm font-bold text-[#172B4D]">
                                Edit Kategori: {editingCategory.name}
                            </h3>
                            <button
                                type="button"
                                onClick={() => setEditingCategory(null)}
                                className="text-gray-400 hover:text-gray-700"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>

                        <form onSubmit={handleUpdate} className="space-y-4">
                            <div className="space-y-1">
                                <label className="block text-xs font-semibold text-[#172B4D]">
                                    Nama Kategori
                                </label>
                                <input
                                    type="text"
                                    required
                                    value={editForm.data.name}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'name',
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
                                    onClick={() => setEditingCategory(null)}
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
