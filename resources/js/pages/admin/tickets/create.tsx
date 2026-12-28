import AdminLayout from '@/layouts/admin-layout';
import type { SharedProps } from '@/types/ui';
import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { AlertCircle, ArrowLeft, Send, ShieldAlert, UserCheck } from 'lucide-react';
import type { FormEvent } from 'react';

type Category = { id: number; name: string; description?: string | null };
type Priority = { id: number; name: string; level: number };
type Status = { id: number; name: string; system_key?: string | null; order: number };
type Department = { id: number; name: string; code?: string | null };

type Staff = { id: number; name: string };

type Props = {
    categories: Category[];
    priorities: Priority[];
    statuses: Status[];
    departments: Department[];
    picUsers: Staff[];
};

export default function AdminTicketCreate({
    categories,
    priorities,
    statuses,
    departments,
    picUsers,
}: Props) {
    const { auth } = usePage<SharedProps>().props;
    const isSuperadmin = auth.user?.roles?.includes('Superadmin') ?? false;
    const picOptions = isSuperadmin
        ? picUsers
        : picUsers.filter((staff) => staff.id === auth.user?.id);

    const { data, setData, post, processing, errors } = useForm({
        reporter_name: '',
        reporter_department: '',
        reporter_floor: '5',
        location: '',
        category_id: '',
        department_id: '',
        priority_id: '',
        status_id: statuses.find((s) => s.system_key === 'open')?.id.toString() || '',
        pic_id: '',
        title: '',
        description: '',
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        post('/admin/tiket');
    };

    return (
        <AdminLayout title="Catat Tiket atas Nama Karyawan">
            <Head title="Buat Tiket atas Nama Karyawan" />

            <div className="mb-6">
                <Link
                    href="/admin/tiket"
                    className="inline-flex items-center gap-1 text-xs text-[#526174] hover:text-[#174A8B] transition-colors mb-2"
                >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    <span>Kembali ke Daftar Tiket</span>
                </Link>
                <h1 className="text-xl font-bold tracking-tight text-[#172B4D]">
                    Pencatatan Tiket atas Nama Karyawan (Walk-in / Telepon / Chat)
                </h1>
                <p className="text-xs text-[#526174]">
                    Gunakan formulir ini untuk mendokumentasikan kendala IT yang dilaporkan langsung oleh karyawan secara lisan, telepon, atau pesan singkat.
                </p>
            </div>

            <form onSubmit={handleSubmit} className="space-y-6">
                {/* 1. Informasi Karyawan Pelapor */}
                <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                    <h2 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 mb-4 border-b border-[#D9E0E8]">
                        1. Informasi Karyawan yang Melaporkan
                    </h2>

                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        <div className="space-y-1.5">
                            <label htmlFor="reporter_name" className="block text-xs font-semibold text-[#172B4D]">
                                Nama Karyawan Pelapor <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="reporter_name"
                                type="text"
                                required
                                value={data.reporter_name}
                                onChange={(e) => setData('reporter_name', e.target.value)}
                                placeholder="Nama karyawan yang mengalami kendala"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.reporter_name && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.reporter_name}
                                </p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <label htmlFor="reporter_department" className="block text-xs font-semibold text-[#172B4D]">
                                Departemen / Bagian <span className="text-[#B42318]">*</span>
                            </label>
                            <select
                                id="reporter_department"
                                required
                                value={data.reporter_department}
                                onChange={(e) => setData('reporter_department', e.target.value)}
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            >
                                <option value="">-- Pilih Departemen / Bagian --</option>
                                {departments.map((d) => (
                                    <option key={d.id} value={d.name}>
                                        {d.name}
                                    </option>
                                ))}
                            </select>
                            {errors.reporter_department && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.reporter_department}
                                </p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <label htmlFor="reporter_floor" className="block text-xs font-semibold text-[#172B4D]">
                                Lantai (Opsional)
                            </label>
                            <input
                                id="reporter_floor"
                                type="text"
                                value={data.reporter_floor}
                                onChange={(e) => setData('reporter_floor', e.target.value)}
                                placeholder="Contoh: 5"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                        </div>

                        <div className="space-y-1.5">
                            <label htmlFor="location" className="block text-xs font-semibold text-[#172B4D]">
                                Lokasi / Ruangan (Opsional)
                            </label>
                            <input
                                id="location"
                                type="text"
                                value={data.location}
                                onChange={(e) => setData('location', e.target.value)}
                                placeholder="Contoh: Ruang Arsip"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                        </div>
                    </div>
                </div>

                {/* 2. Detail & Klasifikasi Kendala */}
                <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                    <h2 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 mb-4 border-b border-[#D9E0E8]">
                        2. Detail Kendala & Triase Awal
                    </h2>

                    <div className="space-y-4">
                        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                            {/* Kategori */}
                            <div className="space-y-1.5">
                                <label htmlFor="category_id" className="block text-xs font-semibold text-[#172B4D]">
                                    Kategori Kendala <span className="text-[#B42318]">*</span>
                                </label>
                                <select
                                    id="category_id"
                                    required
                                    value={data.category_id}
                                    onChange={(e) => setData('category_id', e.target.value)}
                                    className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                                >
                                    <option value="">-- Pilih Kategori --</option>
                                    {categories.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {c.name}
                                        </option>
                                    ))}
                                </select>
                                {errors.category_id && (
                                    <p className="text-xs text-[#B42318]">{errors.category_id}</p>
                                )}
                            </div>

                            {/* Prioritas Awal */}
                            <div className="space-y-1.5">
                                <label htmlFor="priority_id" className="block text-xs font-semibold text-[#172B4D]">
                                    Prioritas Awal
                                </label>
                                <select
                                    id="priority_id"
                                    value={data.priority_id}
                                    onChange={(e) => setData('priority_id', e.target.value)}
                                    className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                                >
                                    <option value="">-- Tentukan Nanti (Triase) --</option>
                                    {priorities.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            {p.name}
                                        </option>
                                    ))}
                                </select>
                            </div>

                            {/* Penugasan PIC */}
                            <div className="space-y-1.5">
                                <label htmlFor="pic_id" className="block text-xs font-semibold text-[#172B4D]">
                                    Petugas IT (PIC)
                                </label>
                                <select
                                    id="pic_id"
                                    value={data.pic_id}
                                    onChange={(e) => setData('pic_id', e.target.value)}
                                    className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                                >
                                    <option value="">-- Belum Ditugaskan --</option>
                                    {picOptions.map((s) => (
                                        <option key={s.id} value={s.id}>
                                            {s.id === auth.user?.id ? `${s.name} (Anda)` : s.name}
                                        </option>
                                    ))}
                                </select>
                                {!isSuperadmin && (
                                    <p className="text-[11px] text-[#526174]">
                                        Sebagai IT Staff, Anda hanya dapat menugaskan diri sendiri sebagai PIC.
                                    </p>
                                )}
                            </div>
                        </div>

                        {/* Judul Kendala */}
                        <div className="space-y-1.5">
                            <label htmlFor="title" className="block text-xs font-semibold text-[#172B4D]">
                                Judul / Ringkasan Kendala <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="title"
                                type="text"
                                required
                                value={data.title}
                                onChange={(e) => setData('title', e.target.value)}
                                placeholder="Contoh: Permohonan instalasi antivirus dan cek koneksi printer"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.title && (
                                <p className="text-xs text-[#B42318]">{errors.title}</p>
                            )}
                        </div>

                        {/* Deskripsi */}
                        <div className="space-y-1.5">
                            <label htmlFor="description" className="block text-xs font-semibold text-[#172B4D]">
                                Penjelasan Kendala <span className="text-[#B42318]">*</span>
                            </label>
                            <textarea
                                id="description"
                                required
                                rows={4}
                                value={data.description}
                                onChange={(e) => setData('description', e.target.value)}
                                placeholder="Tuliskan keterangan yang disampaikan oleh karyawan secara jelas..."
                                className="w-full p-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.description && (
                                <p className="text-xs text-[#B42318]">{errors.description}</p>
                            )}
                        </div>
                    </div>
                </div>

                {/* Actions */}
                <div className="flex items-center justify-between">
                    <Link
                        href="/admin/tiket"
                        className="px-4 py-2 text-xs font-semibold text-[#526174] hover:text-[#172B4D] hover:bg-gray-100 rounded-lg transition-colors"
                    >
                        Batal
                    </Link>

                    <button
                        type="submit"
                        disabled={processing}
                        className="inline-flex items-center gap-2 px-5 py-2.5 text-xs sm:text-sm font-semibold text-white bg-[#174A8B] hover:bg-[#123B70] disabled:opacity-50 rounded-lg shadow-xs transition-colors"
                    >
                        <Send className="w-4 h-4" />
                        <span>{processing ? 'Menyimpan Tiket...' : 'Simpan Tiket atas Nama'}</span>
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
