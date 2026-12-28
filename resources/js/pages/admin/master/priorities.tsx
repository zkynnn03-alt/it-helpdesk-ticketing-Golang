import PriorityBadge from '@/components/ui/priority-badge';
import ColorField from '@/components/admin/color-field';
import { InfoTooltip } from '@/components/info-tooltip';
import AdminLayout from '@/layouts/admin-layout';
import { Head, router, useForm } from '@inertiajs/react';
import { Edit2, Plus, Sliders, Trash2, X } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import { toast } from 'sonner';

const DEFAULT_COLOR = '#64748B';

type Priority = {
    id: number;
    name: string;
    level: number;
    color_token: string;
    color_hex?: string | null;
    is_active: boolean;
    tickets_count: number;
};

type Props = {
    priorities: Priority[];
};

export default function MasterPriorities({ priorities }: Props) {
    const [editingPriority, setEditingPriority] = useState<Priority | null>(
        null,
    );
    const confirm = useConfirm({
        title: 'Hapus Prioritas',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    const createForm = useForm({
        name: '',
        level: '',
        color_hex: DEFAULT_COLOR,
    });

    const editForm = useForm({
        name: '',
        level: '',
        color_hex: DEFAULT_COLOR,
        is_active: true,
    });

    const handleCreate = (e: FormEvent) => {
        e.preventDefault();
        createForm.post('/admin/master/prioritas', {
            onSuccess: () => createForm.reset(),
        });
    };

    const startEdit = (p: Priority) => {
        setEditingPriority(p);
        editForm.setData({
            name: p.name,
            level: p.level.toString(),
            color_hex: p.color_hex ?? DEFAULT_COLOR,
            is_active: p.is_active,
        });
        editForm.clearErrors();
    };

    const handleUpdate = (e: FormEvent) => {
        e.preventDefault();
        if (!editingPriority) return;
        editForm.put(`/admin/master/prioritas/${editingPriority.id}`, {
            onSuccess: () => setEditingPriority(null),
        });
    };

    const handleDelete = async (p: Priority) => {
        if (p.tickets_count > 0) {
            toast.error(`Prioritas ${p.name} tidak dapat dihapus`, {
                description: `Prioritas ini masih digunakan oleh ${p.tickets_count} tiket.`,
            });
            return;
        }
        if (
            await confirm(
                `Prioritas '${p.name}' akan dihapus. Tindakan ini tidak dapat dibatalkan.`,
            )
        ) {
            router.delete(`/admin/master/prioritas/${p.id}`);
        }
    };

    return (
        <AdminLayout title="Master Data Tingkat Prioritas">
            <Head title="Kelola Prioritas Tiket" />

            <div className="grid grid-cols-1 gap-6 lg:h-[calc(100dvh-7rem)] lg:min-h-0 lg:grid-cols-3">
                {/* Form Tambah (1 Col) */}
                <div className="h-fit rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs lg:h-full lg:min-h-0 lg:overflow-y-auto">
                    <div className="mb-4 flex items-center gap-2 border-b border-[#D9E0E8] pb-3">
                        <Sliders className="h-4 w-4 text-[#174A8B]" />
                        <h2 className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            Tambah Prioritas Baru
                        </h2>
                    </div>

                    <form onSubmit={handleCreate} className="space-y-4">
                        <div className="space-y-1">
                            <label
                                htmlFor="create-pri-name"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Nama Prioritas{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="create-pri-name"
                                type="text"
                                required
                                value={createForm.data.name}
                                onChange={(e) =>
                                    createForm.setData('name', e.target.value)
                                }
                                placeholder="Contoh: Urgent"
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
                                htmlFor="create-pri-lvl"
                                className="flex items-center gap-1 text-xs font-semibold text-[#172B4D]"
                            >
                                Level Urgensi
                                <InfoTooltip
                                    content="Skala 1–5. Nilai 1 = prioritas terendah; makin besar angkanya, makin mendesak."
                                    ariaLabel="Keterangan level urgensi"
                                />
                            </label>
                            <input
                                id="create-pri-lvl"
                                type="number"
                                min={1}
                                max={10}
                                required
                                value={createForm.data.level}
                                onChange={(e) =>
                                    createForm.setData('level', e.target.value)
                                }
                                placeholder="Contoh: 5"
                                className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                            />
                            {createForm.errors.level && (
                                <p className="text-xs text-[#B42318]">
                                    {createForm.errors.level}
                                </p>
                            )}
                        </div>

                        <ColorField
                            id="create-pri-color"
                            label="Warna Indikator"
                            value={createForm.data.color_hex}
                            onChange={(value) =>
                                createForm.setData('color_hex', value)
                            }
                            error={createForm.errors.color_hex}
                            hint="Warna dipakai pada badge prioritas di seluruh halaman."
                        />

                        <div className="rounded-lg border border-[#D9E0E8] bg-[#F8FAFC] px-3 py-2.5">
                            <p className="mb-1.5 text-[10px] font-semibold tracking-wider text-[#526174] uppercase">
                                Pratinjau Badge
                            </p>
                            <PriorityBadge
                                name={createForm.data.name || 'Prioritas Baru'}
                                level={
                                    Number(createForm.data.level) || undefined
                                }
                                colorHex={createForm.data.color_hex}
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={createForm.processing}
                            className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-2 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70] disabled:opacity-50"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            <span>Simpan Prioritas</span>
                        </button>
                    </form>
                </div>

                {/* Tabel Prioritas (2 Cols) */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white shadow-2xs lg:col-span-2 lg:flex lg:h-full lg:min-h-0 lg:flex-col">
                    <div className="flex shrink-0 items-center justify-between border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
                        <span className="font-semibold text-[#172B4D]">
                            Tingkat Prioritas ({priorities.length})
                        </span>
                    </div>

                    <div className="overflow-x-auto rounded-b-xl lg:min-h-0 lg:flex-1 lg:overflow-y-auto">
                        <table className="w-full text-left text-xs">
                            <thead className="sticky top-0 z-10 border-b border-[#D9E0E8] bg-[#F4F6F9] text-[11px] font-semibold text-[#526174] uppercase shadow-[inset_0_-1px_0_#D9E0E8]">
                                <tr>
                                    <th className="px-4 py-2.5">Level</th>
                                    <th className="px-4 py-2.5">
                                        Nama & Tampilan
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
                                {priorities.map((p) => (
                                    <tr
                                        key={p.id}
                                        className="transition-colors hover:bg-slate-50"
                                    >
                                        <td className="px-4 py-3 font-mono font-bold text-[#174A8B]">
                                            Level {p.level}
                                        </td>
                                        <td className="px-4 py-3 font-semibold text-[#172B4D]">
                                            <PriorityBadge
                                                name={p.name}
                                                level={p.level}
                                                colorHex={p.color_hex}
                                                colorToken={p.color_token}
                                            />
                                        </td>
                                        <td className="px-4 py-3">
                                            <div className="inline-flex items-center gap-2 font-mono text-[#526174]">
                                                <span
                                                    aria-hidden
                                                    className="h-3 w-3 rounded-full border border-black/10"
                                                    style={{
                                                        backgroundColor:
                                                            p.color_hex ??
                                                            DEFAULT_COLOR,
                                                    }}
                                                />
                                                {p.color_hex ?? '-'}
                                            </div>
                                        </td>
                                        <td className="px-4 py-3 text-center font-semibold text-[#174A8B]">
                                            {p.tickets_count}
                                        </td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap">
                                            <div className="flex items-center justify-end gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => startEdit(p)}
                                                    className="rounded p-1.5 text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                                                >
                                                    <Edit2 className="h-3.5 w-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    disabled={
                                                        p.tickets_count > 0
                                                    }
                                                    onClick={() =>
                                                        handleDelete(p)
                                                    }
                                                    className={`rounded p-1.5 transition-colors ${
                                                        p.tickets_count > 0
                                                            ? 'cursor-not-allowed text-gray-300'
                                                            : 'text-[#B42318] hover:bg-red-50'
                                                    }`}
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

            {/* Modal Edit Prioritas */}
            {editingPriority && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
                    <div className="w-full max-w-md rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xl">
                        <div className="mb-4 flex items-center justify-between border-b border-[#D9E0E8] pb-3">
                            <h3 className="text-sm font-bold text-[#172B4D]">
                                Edit Prioritas: {editingPriority.name}
                            </h3>
                            <button
                                type="button"
                                onClick={() => setEditingPriority(null)}
                                className="text-gray-400 hover:text-gray-700"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>

                        <form onSubmit={handleUpdate} className="space-y-4">
                            <div className="space-y-1">
                                <label className="block text-xs font-semibold text-[#172B4D]">
                                    Nama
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
                                <label className="flex items-center gap-1 text-xs font-semibold text-[#172B4D]">
                                    Level
                                    <InfoTooltip
                                        content="Skala 1–10. Nilai 1 = prioritas terendah; makin besar angkanya, makin mendesak."
                                        ariaLabel="Keterangan level urgensi"
                                    />
                                </label>
                                <input
                                    type="number"
                                    min={1}
                                    max={10}
                                    required
                                    value={editForm.data.level}
                                    onChange={(e) =>
                                        editForm.setData(
                                            'level',
                                            e.target.value,
                                        )
                                    }
                                    className="h-9 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:outline-none"
                                />
                            </div>

                            <ColorField
                                id="edit-pri-color"
                                label="Warna Indikator"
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
                                <PriorityBadge
                                    name={editForm.data.name}
                                    level={Number(editForm.data.level) || undefined}
                                    colorHex={editForm.data.color_hex}
                                />
                            </div>

                            <div className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    id="edit-pri-active"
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
                                    htmlFor="edit-pri-active"
                                    className="text-xs font-medium text-[#172B4D]"
                                >
                                    Aktif
                                </label>
                            </div>

                            <div className="flex items-center justify-end gap-2 border-t border-[#D9E0E8] pt-3">
                                <button
                                    type="button"
                                    onClick={() => setEditingPriority(null)}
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
