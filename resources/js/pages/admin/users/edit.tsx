import AdminLayout from '@/layouts/admin-layout';
import { Head, Link, useForm, router } from '@inertiajs/react';
import { AlertCircle, ArrowLeft, Save, Trash2 } from 'lucide-react';
import type { FormEvent } from 'react';
import { useConfirm } from '@/hooks/use-confirm';
import Swal from 'sweetalert2';

type RoleItem = { id: number; name: string };

type Props = {
    user: {
        id: number;
        name: string;
        email: string;
        roles: { id: number; name: string }[];
    };
    roles: RoleItem[];
};

export default function UserEdit({ user, roles }: Props) {
    // Filter out Superadmin from dropdown for non-primary Superadmin
    const assignableRoles = roles.filter((r) => r.name !== 'Superadmin');
    const confirm = useConfirm({
        title: 'Hapus Pengguna',
        confirmText: 'Ya, hapus',
        cancelText: 'Batal',
        confirmColor: '#B42318',
    });

    const { data, setData, put, processing, errors } = useForm({
        name: user.name,
        email: user.email,
        password: '',
        password_confirmation: '',
        role: user.roles?.[0]?.name || '',
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        put(`/admin/users/${user.id}`);
    };

    const handleDelete = async () => {
        if (
            await confirm(
                `Pengguna "${user.name}" akan dihapus. Tindakan ini tidak dapat dibatalkan.`
            )
        ) {
            router.delete(`/admin/users/${user.id}`, {
                preserveScroll: true,
                onSuccess: () => {
                    router.visit('/admin/users');
                },
            });
        }
    };

    return (
        <AdminLayout title={`Edit Pengguna: ${user.name}`}>
            <Head title={`Edit ${user.name}`} />

            <div className="mb-6">
                <Link
                    href="/admin/users"
                    className="inline-flex items-center gap-1 text-xs text-[#526174] hover:text-[#174A8B] transition-colors mb-2"
                >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    <span>Kembali ke Daftar Pengguna</span>
                </Link>
                <h1 className="text-xl font-bold tracking-tight text-[#172B4D]">
                    Edit Pengguna: {user.name}
                </h1>
                <p className="text-xs text-[#526174]">
                    Perbarui informasi dan role pengguna. Kosongkan password jika tidak ingin mengubah.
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
                                Password Baru
                            </label>
                            <input
                                id="password"
                                type="password"
                                value={data.password}
                                onChange={(e) => setData('password', e.target.value)}
                                placeholder="Kosongkan jika tidak diubah"
                                className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                            />
                            <p className="text-[10px] text-[#526174]">
                                Biarkan kosong untuk mempertahankan password saat ini.
                            </p>
                        </div>

                        {/* Password Confirmation */}
                        <div className="space-y-1.5">
                            <label htmlFor="password_confirmation" className="block text-xs font-semibold text-[#172B4D]">
                                Konfirmasi Password Baru
                            </label>
                            <input
                                id="password_confirmation"
                                type="password"
                                value={data.password_confirmation}
                                onChange={(e) => setData('password_confirmation', e.target.value)}
                                placeholder="Masukkan ulang password baru"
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
                                Saat ini: {user.roles?.map((r) => r.name).join(', ') || 'Tanpa role'}
                            </p>
                        </div>
                    </div>
                </div>

                {/* Actions */}
                <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                        <Link
                            href="/admin/users"
                            className="px-4 py-2 text-xs font-semibold text-[#526174] hover:text-[#172B4D] hover:bg-gray-100 rounded-lg transition-colors"
                        >
                            Batal
                        </Link>
                        <button
                            type="button"
                            onClick={handleDelete}
                            className="px-4 py-2 text-xs font-semibold text-[#B42318] hover:bg-red-50 rounded-md transition-colors"
                        >
                            <Trash2 className="w-3.5 h-3.5" />
                            <span>Hapus Pengguna</span>
                        </button>
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className="inline-flex items-center gap-2 px-5 py-2.5 text-xs sm:text-sm font-semibold text-white bg-[#174A8B] hover:bg-[#123B70] disabled:opacity-50 rounded-lg shadow-xs transition-colors"
                    >
                        <Save className="w-4 h-4" />
                        <span>{processing ? 'Menyimpan Perubahan...' : 'Simpan Perubahan'}</span>
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
