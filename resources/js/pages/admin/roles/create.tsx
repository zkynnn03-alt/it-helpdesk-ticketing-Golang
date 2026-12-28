import AdminLayout from '@/layouts/admin-layout';
import { Head, Link, useForm } from '@inertiajs/react';
import { AlertCircle, ArrowLeft, Check, Send, ShieldCheck, UserPlus } from 'lucide-react';
import type { FormEvent } from 'react';

type PermissionItem = { id: number; name: string };

type Props = {
    permissions: PermissionItem[];
};

export default function RoleCreate({ permissions = [] }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        name: '',
        permissions: [] as string[],
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        post('/admin/roles');
    };

    const togglePermission = (permissionId: number) => {
        setData('permissions', data.permissions.includes(permissionId.toString())
            ? data.permissions.filter((id) => id !== permissionId.toString())
            : [...data.permissions, permissionId.toString()]);
    };

    const isPermissionChecked = (permissionId: number) =>
        data.permissions.includes(permissionId.toString());

    return (
        <AdminLayout title="Tambah Role Baru">
            <Head title="Tambah Role" />

            <div className="mb-6">
                <Link
                    href="/admin/roles"
                    className="inline-flex items-center gap-1 text-xs text-[#526174] hover:text-[#174A8B] transition-colors mb-2"
                >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    <span>Kembali ke Daftar Role</span>
                </Link>
                <h1 className="text-xl font-bold tracking-tight text-[#172B4D]">
                    Tambah Role Baru
                </h1>
                <p className="text-xs text-[#526174]">
                    Isi nama role dan pilih izin (permission) yang akan dimiliki role ini.
                </p>
            </div>

            <form onSubmit={handleSubmit} className="space-y-6">
                <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                    <h2 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 mb-4 border-b border-[#D9E0E8]">
                        Detail Role
                    </h2>

                    <div className="space-y-1.5">
                        <label htmlFor="name" className="block text-xs font-semibold text-[#172B4D]">
                            Nama Role <span className="text-[#B42318]">*</span>
                        </label>
                        <input
                            id="name"
                            type="text"
                            required
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                            placeholder="Contoh: IT Staff, Pemantau, Supervisor"
                            className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-[#D9E0E8] focus:outline-none focus:ring-2 focus:ring-[#174A8B]/20 focus:border-[#174A8B]"
                        />
                        {errors.name && (
                            <p className="text-xs text-[#B42318] flex items-center gap-1">
                                <AlertCircle className="w-3.5 h-3.5" />
                                {errors.name}
                            </p>
                        )}
                    </div>
                </div>

                <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                    <h2 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 mb-4 border-b border-[#D9E0E8]">
                        Izin (Permission)
                    </h2>
                    <p className="text-xs text-[#526174] mb-4">
                        Pilih izin yang dimiliki role ini. Role akan memiliki semua izin yang dicentang di bawah.
                    </p>

                    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                        {permissions.map((perm) => (
                            <label
                                key={perm.id}
                                className="flex items-center gap-2 p-2 rounded-lg border border-[#D9E0E8] hover:bg-[#F4F6F9] hover:border-[#174A8B]/30 transition-colors cursor-pointer"
                            >
                                <input
                                    type="checkbox"
                                    checked={isPermissionChecked(perm.id)}
                                    onChange={() => togglePermission(perm.id)}
                                    className="w-4 h-4 text-[#174A8B] border-[#D9E0E8] rounded focus:ring-[#174A8B]"
                                />
                                <span className="text-xs sm:text-sm text-[#172B4D]">{perm.name}</span>
                            </label>
                        ))}
                    </div>

                    {errors.permissions && (
                        <p className="text-xs text-[#B42318] flex items-center gap-1 mt-2">
                            <AlertCircle className="w-3.5 h-3.5" />
                            {errors.permissions}
                        </p>
                    )}
                </div>

                {/* Actions */}
                <div className="flex items-center justify-between">
                    <Link
                        href="/admin/roles"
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
                        <span>{processing ? 'Menyimpan Role...' : 'Simpan Role'}</span>
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
