import GuestLayout from '@/layouts/guest-layout';
import { Head, Link, useForm } from '@inertiajs/react';
import { AlertCircle, ArrowLeft, Send } from 'lucide-react';
import type { FormEvent } from 'react';
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from '@/components/ui/select';

type Category = {
    id: number;
    name: string;
    description?: string | null;
};

type Props = {
    categories: Category[];
    departments: string[];
};

export default function CreateTicket({ categories, departments }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        reporter_name: '',
        reporter_department: '',
        reporter_floor: '5',
        location: '',
        category_id: '',
        description: '',
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        post('/buat-tiket');
    };

    return (
        <GuestLayout>
            <Head title="Buat Tiket Kendala IT" />

            <div className="landing-enter landing-enter-delay-1 mb-6">
                <Link
                    href="/"
                    className="mb-3 inline-flex items-center gap-1.5 text-xs font-medium text-[#526174] transition-colors hover:text-[#174A8B]"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Kembali ke Beranda</span>
                </Link>
                <h1 className="text-2xl font-bold tracking-tight text-[#172B4D]">
                    Formulir Pelaporan Kendala IT
                </h1>
                <p className="mt-1 text-sm text-[#526174]">
                    Isi informasi di bawah ini dengan jelas agar tim IT dapat
                    segera mengidentifikasi dan menangani masalah Anda.
                </p>
            </div>

            <form onSubmit={handleSubmit} className="space-y-6">
                {/* 1. Informasi Pelapor */}
                <div className="landing-enter landing-enter-delay-2 rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xs sm:p-6">
                    <div className="mb-4 border-b border-[#D9E0E8] pb-3">
                        <h2 className="text-sm font-bold tracking-wider text-[#172B4D] uppercase">
                            1. Informasi Pelapor
                        </h2>
                        <p className="mt-0.5 text-xs text-[#526174]">
                            Identitas Anda untuk koordinasi penanganan teknis
                            oleh petugas IT.
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                        {/* Nama Pelapor */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="reporter_name"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Nama Lengkap{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="reporter_name"
                                type="text"
                                required
                                value={data.reporter_name}
                                onChange={(e) =>
                                    setData('reporter_name', e.target.value)
                                }
                                placeholder="Contoh: Budi Santoso"
                                className={`h-11 w-full rounded-lg border bg-white px-3.5 text-sm transition-all focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none ${
                                    errors.reporter_name
                                        ? 'border-[#B42318] focus:border-[#B42318]'
                                        : 'border-[#D9E0E8] focus:border-[#174A8B]'
                                }`}
                                aria-invalid={!!errors.reporter_name}
                                aria-describedby={
                                    errors.reporter_name
                                        ? 'reporter_name-error'
                                        : undefined
                                }
                            />
                            {errors.reporter_name && (
                                <p
                                    id="reporter_name-error"
                                    className="flex items-center gap-1 text-xs text-[#B42318]"
                                >
                                    <AlertCircle className="h-3.5 w-3.5" />
                                    {errors.reporter_name}
                                </p>
                            )}
                        </div>

                        {/* Departemen */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="reporter_department"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Departemen / Bagian{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <Select
                                value={data.reporter_department}
                                onValueChange={(value) =>
                                    setData('reporter_department', value)
                                }
                                required
                            >
                                <SelectTrigger
                                    id="reporter_department"
                                    className={`interactive-hover h-11 w-full rounded-lg bg-white px-3.5 text-sm focus:ring-2 focus:ring-[#174A8B]/20 ${
                                        errors.reporter_department
                                            ? 'border-[#B42318] focus:border-[#B42318]'
                                            : 'border-[#D9E0E8] focus:border-[#174A8B]'
                                    }`}
                                    aria-invalid={!!errors.reporter_department}
                                    aria-describedby={
                                        errors.reporter_department
                                            ? 'reporter_department-error'
                                            : undefined
                                    }
                                >
                                    <SelectValue placeholder="Pilih departemen / bagian" />
                                </SelectTrigger>
                                <SelectContent>
                                    {departments.map((department) => (
                                        <SelectItem
                                            key={department}
                                            value={department}
                                        >
                                            {department}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                            {errors.reporter_department && (
                                <p
                                    id="reporter_department-error"
                                    className="flex items-center gap-1 text-xs text-[#B42318]"
                                >
                                    <AlertCircle className="h-3.5 w-3.5" />
                                    {errors.reporter_department}
                                </p>
                            )}
                        </div>

                        {/* Lantai */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="reporter_floor"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Lantai{' '}
                                <span className="text-xs font-normal text-[#526174]">
                                    (Opsional)
                                </span>
                            </label>
                            <input
                                id="reporter_floor"
                                type="text"
                                value={data.reporter_floor}
                                onChange={(e) =>
                                    setData('reporter_floor', e.target.value)
                                }
                                placeholder="Contoh: 5"
                                className="h-11 w-full rounded-lg border border-[#D9E0E8] bg-white px-3.5 text-sm transition-all focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none"
                            />
                        </div>

                        {/* Lokasi / Ruangan */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="location"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Ruangan / Meja{' '}
                                <span className="text-xs font-normal text-[#526174]">
                                    (Opsional)
                                </span>
                            </label>
                            <input
                                id="location"
                                type="text"
                                value={data.location}
                                onChange={(e) =>
                                    setData('location', e.target.value)
                                }
                                placeholder="Contoh: Ruang Rapat 2 / Meja 14"
                                className="h-11 w-full rounded-lg border border-[#D9E0E8] bg-white px-3.5 text-sm transition-all focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none"
                            />
                        </div>
                    </div>
                </div>

                {/* 2. Detail Kendala */}
                <div className="landing-enter landing-enter-delay-3 rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-xs sm:p-6">
                    <div className="mb-4 border-b border-[#D9E0E8] pb-3">
                        <h2 className="text-sm font-bold tracking-wider text-[#172B4D] uppercase">
                            2. Detail Kendala
                        </h2>
                        <p className="mt-0.5 text-xs text-[#526174]">
                            Pilih kategori yang sesuai dan jelaskan masalah yang
                            dihadapi.
                        </p>
                    </div>

                    <div className="space-y-4">
                        {/* Kategori Kendala */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="category_id"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Kategori Kendala{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <select
                                id="category_id"
                                required
                                value={data.category_id}
                                onChange={(e) =>
                                    setData('category_id', e.target.value)
                                }
                                className={`h-11 w-full rounded-lg border bg-white px-3.5 text-sm transition-all focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none ${
                                    errors.category_id
                                        ? 'border-[#B42318] focus:border-[#B42318]'
                                        : 'border-[#D9E0E8] focus:border-[#174A8B]'
                                }`}
                                aria-invalid={!!errors.category_id}
                                aria-describedby={
                                    errors.category_id
                                        ? 'category_id-error'
                                        : undefined
                                }
                            >
                                <option value="">
                                    -- Pilih Kategori Kendala --
                                </option>
                                {categories.map((cat) => (
                                    <option key={cat.id} value={cat.id}>
                                        {cat.name}{' '}
                                        {cat.description
                                            ? `— ${cat.description}`
                                            : ''}
                                    </option>
                                ))}
                            </select>
                            {errors.category_id && (
                                <p
                                    id="category_id-error"
                                    className="flex items-center gap-1 text-xs text-[#B42318]"
                                >
                                    <AlertCircle className="h-3.5 w-3.5" />
                                    {errors.category_id}
                                </p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <div className="flex items-center justify-between">
                                <label
                                    htmlFor="description"
                                    className="block text-xs font-semibold text-[#172B4D]"
                                >
                                    Ringkasan Kendala{' '}
                                    <span className="text-[#B42318]">*</span>
                                </label>
                                <span className="text-[11px] text-[#526174]">
                                    Minimal 10 karakter
                                </span>
                            </div>
                            <textarea
                                id="description"
                                required
                                rows={4}
                                maxLength={5000}
                                value={data.description}
                                onChange={(e) =>
                                    setData('description', e.target.value)
                                }
                                placeholder="Jelaskan kendala yang dialami, sejak kapan terjadi, pesan error yang muncul, dan dampaknya terhadap pekerjaan Anda..."
                                className={`w-full rounded-lg border bg-white p-3 text-sm transition-all focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none ${
                                    errors.description
                                        ? 'border-[#B42318] focus:border-[#B42318]'
                                        : 'border-[#D9E0E8] focus:border-[#174A8B]'
                                }`}
                                aria-invalid={!!errors.description}
                                aria-describedby={
                                    errors.description
                                        ? 'description-error'
                                        : undefined
                                }
                            />
                            {errors.description && (
                                <p
                                    id="description-error"
                                    className="flex items-center gap-1 text-xs text-[#B42318]"
                                >
                                    <AlertCircle className="h-3.5 w-3.5" />
                                    {errors.description}
                                </p>
                            )}
                        </div>
                    </div>
                </div>

                {/* Action Buttons */}
                <div className="landing-enter landing-enter-delay-3 flex items-center justify-between pt-2">
                    <Link
                        href="/"
                        className="rounded-lg px-4 py-2.5 text-sm font-medium text-[#526174] transition-colors hover:bg-gray-100 hover:text-[#172B4D]"
                    >
                        Batal
                    </Link>

                    <button
                        type="submit"
                        disabled={processing}
                        className="inline-flex items-center gap-2 rounded-lg bg-[#174A8B] px-6 py-2.5 text-sm font-semibold text-white shadow-sm transition-all hover:bg-[#123B70] disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        {processing ? (
                            <span>Mengirimkan Tiket...</span>
                        ) : (
                            <>
                                <Send className="h-4 w-4" />
                                <span>Kirim Tiket Sekarang</span>
                            </>
                        )}
                    </button>
                </div>
            </form>
        </GuestLayout>
    );
}
