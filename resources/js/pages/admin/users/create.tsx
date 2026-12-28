import AdminLayout from '@/layouts/admin-layout';
import { Head, Link, useForm } from '@inertiajs/react';
import { AlertCircle, ArrowLeft, Send } from 'lucide-react';
import type { FormEvent } from 'react';

type RoleItem = { id: number; name: string };

type Props = {
    roles: RoleItem[];
};

export default function UserCreate({ roles }: Props) {
    // Filter out Superadmin from dropdown — hanya Superadmin utama yang bisa membuat Superadmin
    const assignableRoles = roles.filter((r) => r.name !== 'Superadmin');

    const { data, setData, post, processing, errors } = useForm({
        name: '',
        email: '',
        password: '',
        password_confirmation: '',
        role: '',
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        post('/admin/users');
    };

    return (
        <AdminLayout title="Tambah Pengguna Baru">
            <Head title="Tambah Pengguna" />

            <div className="mb-6">
                <Link
                    href="/admin/users"
                    className="inline-flex items-center gap-1 text-xs text-[#526174] hover:text-[#174A8B] transition-colors mb-2"
                >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    <span>Kembali ke Daftar Pengguna</span>
                </Link>
                <h1 className="text-xl font-bold tracking-tight text-[#172B4D]">
                    Tambah Pengguna Baru
                </h1>
                <p className="text-xs text-[#526174]">
                    Isi formulir berikut untuk menambahkan pengguna admin baru dan menetapkan role yang sesuai.
                </p>
            </div>

            <form onSubmit={handleSubmit} className="space-y-6">
                <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                    <h2 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 mb-4 border-b border-[#D9E0E8]">
                        Informasi Pengguna
                    </h2>

                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        {/* Nama */}
                        <div className="space-y-1.5">
                            <label htmlFor="name" className="block text-xs font-semibold text-[#172B4D]">
                                Nama Lengkap <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="name"
                                type="text"
                                required
                                value={data.name}
                                onChange={(e) => setData('name', e.target.value)}
                                placeholder="Nama lengkap pengguna"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.name && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.name}
                                </p>
                            )}
                        </div>

                        {/* Email */}
                        <div className="space-y-1.5">
                            <label htmlFor="email" className="block text-xs font-semibold text-[#172B4D]">
                                Email <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="email"
                                type="email"
                                required
                                value={data.email}
                                onChange={(e) => setData('email', e.target.value)}
                                placeholder="nama@perusahaan.com"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.email && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.email}
                                </p>
                            )}
                        </div>

                        {/* Password */}
                        <div className="space-y-1.5">
                            <label htmlFor="password" className="block text-xs font-semibold text-[#172B4D]">
                                Password <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="password"
                                type="password"
                                required
                                value={data.password}
                                onChange={(e) => setData('password', e.target.value)}
                                placeholder="Minimal 8 karakter"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.password && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.password}
                                </p>
                            )}
                            <p className="text-[10px] text-[#526174]">
                                Password akan di-hash dan disimpan secara aman.
                            </p>
                        </div>

                        {/* Password Confirmation */}
                        <div className="space-y-1.5">
                            <label htmlFor="password_confirmation" className="block text-xs font-semibold text-[#172B4D]">
                                Konfirmasi Password <span className="text-[#B42318]">*</span>
                            </label>
                            <input
                                id="password_confirmation"
                                type="password"
                                required
                                value={data.password_confirmation}
                                onChange={(e) => setData('password_confirmation', e.target.value)}
                                placeholder="Masukkan ulang password"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            {errors.password_confirmation && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.password_confirmation}
                                </p>
                            )}
                        </div>

                        {/* Role */}
                        <div className="space-y-1.5">
                            <label htmlFor="role" className="block text-xs font-semibold text-[#172B4D]">
                                Role <span className="text-[#B42318]">*</span>
                            </label>
                            <select
                                id="role"
                                required
                                value={data.role}
                                onChange={(e) => setData('role', e.target.value)}
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            >
                                <option value="">-- Pilih Role --</option>
                                {assignableRoles.map((r) => (
                                    <option key={r.id} value={r.name}>
                                        {r.name}
                                    </option>
                                ))}
                            </select>
                            {errors.role && (
                                <p className="text-xs text-[#B42318] flex items-center gap-1">
                                    <AlertCircle className="w-3.5 h-3.5" />
                                    {errors.role}
                                </p>
                            )}
                            <p className="text-[10px] text-[#526174]">
                                Role 'Superadmin' tidak dapat ditetapkan melalui formulir ini. Gunakan manajemen Role untuk mengatur hak akses Superadmin.
                            </p>
                        </div>
                    </div>
                </div>

                {/* Actions */}
                <div className="flex items-center justify-between">
                    <Link
                        href="/admin/users"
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
                        <span>{processing ? 'Menyimpan Pengguna...' : 'Simpan Pengguna'}</span>
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
