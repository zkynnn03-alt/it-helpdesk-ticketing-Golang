import PriorityBadge from '@/components/ui/priority-badge';
import StatusBadge from '@/components/ui/status-badge';
import ResolveTicketDialog from '@/components/admin/resolve-ticket-dialog';
import { InfoTooltip } from '@/components/info-tooltip';
import { useConfirm } from '@/hooks/use-confirm';
import AdminLayout from '@/layouts/admin-layout';
import type { SharedProps } from '@/types/ui';
import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import {
    AlertCircle,
    ArrowLeft,
    CheckCircle2,
    Clock,
    Lock,
    Save,
    ShieldAlert,
    UserCheck,
} from 'lucide-react';
import { useState, type FormEvent } from 'react';

type Staff = { id: number; name: string };
type Priority = {
    id: number;
    name: string;
    level: number;
    color_token: string;
    color_hex?: string | null;
};
type Status = {
    id: number;
    name: string;
    order: number;
    color_token: string;
    color_hex?: string | null;
};

type LockInfo = {
    is_locked: boolean;
    is_expired: boolean;
    is_terminal: boolean;
    is_owner: boolean;
    locked_by: { id: number; name: string } | null;
    locked_at: string | null;
    expires_at: string | null;
    can_edit: boolean;
    can_take_over: boolean;
    can_force_take_over: boolean;
    lock_minutes: number;
};

type Props = {
    ticket: {
        id: number;
        ticket_number: string;
        title: string;
        description: string;
        reporter_name: string;
        reporter_department: string;
        pic?: { id: number; name: string } | null;
        department_id?: number | null;
        priority_id?: number | null;
        status_id: number;
        resolution_notes?: string | null;
        category?: { name: string } | null;
        status: { id: number; name: string; color_token: string; color_hex?: string | null };
        priority?: {
            id: number;
            name: string;
            level: number;
            color_token: string;
            color_hex?: string | null;
        } | null;
    };
    priorities: Priority[];
    statuses: Status[];
    allowedStatusIds: number[];
    canBeResolved: boolean;
    picUsers: Staff[];
    lock: LockInfo;
};

export default function TicketEdit({
    ticket,
    priorities,
    statuses,
    allowedStatusIds,
    canBeResolved,
    picUsers,
    lock,
}: Props) {
    const { auth } = usePage<SharedProps>().props;
    const isSuperadmin = auth.user?.roles?.includes('Superadmin') ?? false;
    const [claimed, setClaimed] = useState(false);
    const [resolveOpen, setResolveOpen] = useState(false);
    const needsTakeOver = lock.can_take_over && !claimed;
    const formDisabled = !lock.can_edit || needsTakeOver;
    const confirmTakeOver = useConfirm({
        title: 'Ambil Alih Tiket',
        confirmText: 'Ya, lepas lock',
        cancelText: 'Batal',
        confirmColor: '#174A8B',
    });

    const { data, setData, put, processing, errors } = useForm({
        status_id: ticket.status_id.toString(),
        priority_id: ticket.priority_id ? ticket.priority_id.toString() : '',
        pic_id: ticket.pic?.id ? ticket.pic.id.toString() : '',
        resolution_notes: ticket.resolution_notes || '',
        note: '',
    });

    const availableStatuses = statuses.filter((status) =>
        allowedStatusIds.includes(status.id),
    );

    const selectedStatus = statuses.find(
        (s) => s.id.toString() === data.status_id,
    );
    const selectedPriority = priorities.find(
        (p) => p.id.toString() === data.priority_id,
    );

    const picOptions = isSuperadmin
        ? picUsers
        : picUsers.filter((staff) => staff.id === auth.user?.id);

    const handleTakeOver = () => {
        if (!auth.user) {
            return;
        }

        setData('pic_id', auth.user.id.toString());
        setClaimed(true);
    };

    const handleForceTakeOver = async () => {
        const confirmed = await confirmTakeOver(
            `Tiket sedang ditangani ${lock.locked_by?.name ?? 'petugas lain'} hingga ${lock.expires_at ?? '-'}. Lock akan dilepas dan tindakan ini tercatat sebagai override di riwayat tiket.`,
        );

        if (!confirmed) {
            return;
        }

        router.post(
            `/admin/tiket/${ticket.id}/ambil-alih`,
            {},
            { preserveScroll: true },
        );
    };

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();

        if (formDisabled) {
            return;
        }

        put(`/admin/tiket/${ticket.id}`);
    };

    return (
        <AdminLayout title={`Tindak Lanjuti Tiket ${ticket.ticket_number}`}>
            <Head title={`Edit Tiket ${ticket.ticket_number}`} />

            <div className="mb-6">
                <Link
                    href={`/admin/tiket/${ticket.id}`}
                    className="mb-2 inline-flex items-center gap-1 text-xs text-[#526174] transition-colors hover:text-[#174A8B]"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Kembali ke Detail Tiket</span>
                </Link>
                <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-base font-extrabold text-[#174A8B]">
                        {ticket.ticket_number}
                    </span>
                    <span className="text-xs text-[#526174]">
                        · {ticket.reporter_name} ({ticket.reporter_department})
                    </span>
                </div>
                <h1 className="mt-1 text-xl font-bold tracking-tight text-[#172B4D]">
                    {ticket.title}
                </h1>
            </div>

            {/* Status penguncian tiket */}
            {lock.is_locked && !lock.is_owner && !isSuperadmin && (
                <div className="mb-5 flex items-start gap-2.5 rounded-xl border border-[#F5C2C0] bg-[#FDF3F2] px-4 py-3 text-[#B42318]">
                    <Lock className="mt-0.5 h-4 w-4 shrink-0" />
                    <div className="text-xs sm:text-sm">
                        <p className="font-semibold">
                            Tiket sedang ditangani oleh{' '}
                            {lock.locked_by?.name ?? 'petugas lain'}.
                        </p>
                        <p className="mt-0.5 text-[#7A271A]">
                            Lock berlaku hingga {lock.expires_at ?? '-'}. Anda
                            dapat mengambil alih tiket setelah masa lock
                            berakhir.
                        </p>
                    </div>
                </div>
            )}

            {lock.is_locked && !lock.is_owner && isSuperadmin && (
                <div className="mb-5 flex flex-col gap-3 rounded-xl border border-[#F5C2C0] bg-[#FDF3F2] px-4 py-3 text-[#B42318] sm:flex-row sm:items-center sm:justify-between">
                    <div className="flex items-start gap-2.5 text-xs sm:text-sm">
                        <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0" />
                        <div>
                            <p className="font-semibold">
                                Tiket sedang dipegang{' '}
                                {lock.locked_by?.name ?? 'PIC lain'} hingga{' '}
                                {lock.expires_at ?? '-'}.
                            </p>
                            <p className="mt-0.5 text-[#7A271A]">
                                Form dikunci agar penanganan petugas tersebut
                                tidak tertimpa. Ambil alih untuk melepas lock;
                                tindakan ini tercatat pada riwayat tiket.
                            </p>
                        </div>
                    </div>
                    <button
                        type="button"
                        onClick={handleForceTakeOver}
                        className="inline-flex shrink-0 items-center justify-center gap-1.5 rounded-lg bg-[#B42318] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#8f1c13]"
                    >
                        <UserCheck className="h-3.5 w-3.5" />
                        <span>Ambil Alih &amp; Lepas Lock</span>
                    </button>
                </div>
            )}

            {lock.is_locked && lock.is_owner && (
                <div className="mb-5 flex items-start gap-2.5 rounded-xl border border-[#B8D4F0] bg-[#F1F7FD] px-4 py-3 text-[#174A8B]">
                    <Lock className="mt-0.5 h-4 w-4 shrink-0" />
                    <div className="text-xs sm:text-sm">
                        <p className="font-semibold">
                            Anda adalah PIC tiket ini.
                        </p>
                        <p className="mt-0.5">
                            Lock berlaku hingga {lock.expires_at ?? '-'} dan
                            otomatis diperpanjang setiap kali Anda menyimpan
                            perubahan.
                        </p>
                    </div>
                </div>
            )}

            {lock.can_take_over && !claimed && (
                <div className="mb-5 flex flex-col gap-3 rounded-xl border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900 sm:flex-row sm:items-center sm:justify-between">
                    <div className="flex items-start gap-2.5 text-xs sm:text-sm">
                        <Clock className="mt-0.5 h-4 w-4 shrink-0" />
                        <div>
                            <p className="font-semibold">
                                Masa penanganan PIC sebelumnya telah berakhir.
                            </p>
                            <p className="mt-0.5">
                                {lock.locked_by?.name ?? 'PIC sebelumnya'}{' '}
                                terakhir memegang tiket ini hingga{' '}
                                {lock.expires_at ?? '-'}. Ambil alih tiket untuk
                                melanjutkan penanganan.
                            </p>
                        </div>
                    </div>
                    <button
                        type="button"
                        onClick={handleTakeOver}
                        className="inline-flex shrink-0 items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#123B70]"
                    >
                        <UserCheck className="h-3.5 w-3.5" />
                        <span>Ambil Alih &amp; Klaim</span>
                    </button>
                </div>
            )}

            {lock.can_take_over && claimed && (
                <div className="mb-5 flex items-start gap-2.5 rounded-xl border border-[#B8D4F0] bg-[#F1F7FD] px-4 py-3 text-[#174A8B]">
                    <UserCheck className="mt-0.5 h-4 w-4 shrink-0" />
                    <div className="text-xs sm:text-sm">
                        <p className="font-semibold">
                            Anda siap mengambil alih tiket ini.
                        </p>
                        <p className="mt-0.5">
                            Klik <strong>Simpan Perubahan</strong> untuk
                            mencatat Anda sebagai PIC baru.
                        </p>
                    </div>
                </div>
            )}

            {lock.is_terminal && !lock.can_edit && (
                <div className="mb-5 flex items-start gap-2.5 rounded-xl border border-[#D9E0E8] bg-[#F4F6F9] px-4 py-3 text-[#526174]">
                    <Lock className="mt-0.5 h-4 w-4 shrink-0" />
                    <div className="text-xs sm:text-sm">
                        <p className="font-semibold">Tiket sudah selesai.</p>
                        <p className="mt-0.5">
                            Hanya PIC atau Superadmin yang dapat memperbarui
                            tiket pada status ini.
                        </p>
                    </div>
                </div>
            )}

            <form onSubmit={handleSubmit} className="space-y-6">
                {canBeResolved && (
                    <div className="flex flex-col gap-2 rounded-xl border border-[#B8E6C9] bg-[#E4F4EE]/60 px-4 py-3 text-[#176B50] sm:flex-row sm:items-center sm:justify-between">
                        <p className="flex items-center gap-1 text-xs font-semibold sm:text-sm">
                            Penyelesaian Tiket
                            <InfoTooltip
                                content="Pilih status Resolved pada dropdown Status Tiket, atau klik Selesaikan dengan Bukti Foto untuk melampirkan foto (opsional) tanpa meninggalkan halaman ini."
                                ariaLabel="Keterangan penyelesaian tiket"
                            />
                        </p>
                        <button
                            type="button"
                            onClick={() => setResolveOpen(true)}
                            className="inline-flex shrink-0 items-center justify-center gap-1.5 rounded-lg bg-[#16A34A] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#128a3f]"
                        >
                            <CheckCircle2 className="h-3.5 w-3.5" />
                            <span>Selesaikan dengan Bukti Foto</span>
                        </button>
                    </div>
                )}

                {/* 1. Status & Penugasan PIC */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs sm:p-6">
                    <h2 className="mb-4 border-b border-[#D9E0E8] pb-2 text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                        1. Penugasan & Pembaruan Status
                    </h2>

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                        {/* Status Tiket */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="status_id"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Status Tiket{' '}
                                <span className="text-[#B42318]">*</span>
                            </label>
                            <select
                                id="status_id"
                                required
                                disabled={formDisabled}
                                value={data.status_id}
                                onChange={(e) =>
                                    setData('status_id', e.target.value)
                                }
                                className="h-10 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none sm:text-sm"
                            >
                                {availableStatuses.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {s.name}
                                    </option>
                                ))}
                            </select>
                            {selectedStatus && (
                                <StatusBadge
                                    name={selectedStatus.name}
                                    colorHex={selectedStatus.color_hex}
                                    colorToken={selectedStatus.color_token}
                                    className="mt-1.5"
                                />
                            )}
                            {errors.status_id && (
                                <p className="text-xs text-[#B42318]">
                                    {errors.status_id}
                                </p>
                            )}
                        </div>

                        {/* Prioritas */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="priority_id"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Tingkat Prioritas
                            </label>
                            <select
                                id="priority_id"
                                disabled={formDisabled}
                                value={data.priority_id}
                                onChange={(e) =>
                                    setData('priority_id', e.target.value)
                                }
                                className="h-10 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none sm:text-sm"
                            >
                                <option value="">-- Belum Diset --</option>
                                {priorities.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.name} (Level {p.level})
                                    </option>
                                ))}
                            </select>
                            {selectedPriority && (
                                <PriorityBadge
                                    name={selectedPriority.name}
                                    level={selectedPriority.level}
                                    colorHex={selectedPriority.color_hex}
                                    colorToken={selectedPriority.color_token}
                                    className="mt-1.5"
                                />
                            )}
                        </div>

                        {/* Petugas IT (PIC) */}
                        <div className="space-y-1.5">
                            <label
                                htmlFor="pic_id"
                                className="block text-xs font-semibold text-[#172B4D]"
                            >
                                Petugas IT (PIC Penanganan)
                            </label>
                            <select
                                id="pic_id"
                                disabled={formDisabled}
                                value={data.pic_id}
                                onChange={(e) =>
                                    setData('pic_id', e.target.value)
                                }
                                className="h-10 w-full rounded-lg border border-[#D9E0E8] px-3 text-xs focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none sm:text-sm"
                            >
                                <option value="">-- Belum Ditugaskan --</option>
                                {picOptions.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {s.id === auth.user?.id
                                            ? `${s.name} (Anda)`
                                            : s.name}
                                    </option>
                                ))}
                            </select>
                            {!isSuperadmin && (
                                <p className="text-[11px] text-[#526174]">
                                    Sebagai IT Staff, Anda hanya dapat
                                    menugaskan diri sendiri sebagai PIC.
                                </p>
                            )}
                        </div>
                    </div>
                </div>

                {/* 2. Catatan Solusi / Ringkasan Penyelesaian */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs transition-all sm:p-6">
                    <div className="mb-4 flex items-center justify-between border-b border-[#D9E0E8] pb-2">
                        <h2 className="flex items-center gap-1.5 text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                            <CheckCircle2 className="h-4 w-4 text-[#176B50]" />
                            <span>2. Ringkasan Penyelesaian & Solusi</span>
                            <InfoTooltip
                                content="Opsional. Isian ini disimpan saat tiket diselesaikan, baik lewat dropdown status di atas maupun dialog bukti foto di halaman ini."
                                ariaLabel="Keterangan ringkasan penyelesaian"
                            />
                        </h2>
                        <span className="inline-flex items-center gap-1 text-[11px] text-[#526174]">
                            Tampil ke pelapor
                            <InfoTooltip
                                content="Ringkasan penyelesaian ini ikut tampil pada halaman Cek Status milik pelapor tiket."
                                ariaLabel="Keterangan tampil ke pelapor"
                            />
                        </span>
                    </div>

                    <div className="space-y-2">
                        <textarea
                            id="resolution_notes"
                            rows={3}
                            disabled={formDisabled}
                            value={data.resolution_notes}
                            onChange={(e) =>
                                setData('resolution_notes', e.target.value)
                            }
                            placeholder="Jelaskan tindakan perbaikan atau solusi yang diberikan kepada karyawan..."
                            className="w-full rounded-lg border border-[#D9E0E8] bg-white p-3 text-xs focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none sm:text-sm"
                        />
                        {errors.resolution_notes && (
                            <p className="flex items-center gap-1 text-xs font-medium text-[#B42318]">
                                <AlertCircle className="h-3.5 w-3.5" />
                                {errors.resolution_notes}
                            </p>
                        )}
                    </div>
                </div>

                {/* 3. Catatan Tindakan Internal */}
                <div className="rounded-xl border border-[#D9E0E8] bg-white p-5 shadow-2xs sm:p-6">
                    <h2 className="mb-2 border-b border-[#D9E0E8] pb-2 text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                        3. Tambah Catatan Tindakan Teknis (Internal)
                    </h2>

                    <div className="space-y-1.5">
                        <textarea
                            id="note"
                            rows={2}
                            disabled={formDisabled}
                            value={data.note}
                            onChange={(e) => setData('note', e.target.value)}
                            placeholder="Contoh: Sudah diperiksa langsung di meja karyawan, kabel LAN diganti baru karena pin konektor patah..."
                            className="w-full rounded-lg border border-[#D9E0E8] p-3 text-xs focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none sm:text-sm"
                        />
                    </div>
                </div>

                {/* Submit Actions */}
                <div className="flex items-center justify-between">
                    <Link
                        href={`/admin/tiket/${ticket.id}`}
                        className="rounded-lg px-4 py-2 text-xs font-semibold text-[#526174] transition-colors hover:bg-gray-100 hover:text-[#172B4D]"
                    >
                        Batal
                    </Link>

                    <button
                        type="submit"
                        disabled={processing || formDisabled}
                        className="inline-flex items-center gap-2 rounded-lg bg-[#174A8B] px-5 py-2.5 text-xs font-semibold text-white shadow-xs transition-colors hover:bg-[#123B70] disabled:opacity-50 sm:text-sm"
                    >
                        <Save className="h-4 w-4" />
                        <span>
                            {processing
                                ? 'Menyimpan Perubahan...'
                                : needsTakeOver || lock.can_force_take_over
                                  ? 'Ambil Alih Dulu'
                                  : formDisabled
                                    ? 'Tiket Terkunci'
                                    : 'Simpan Perubahan'}
                        </span>
                    </button>
                </div>
            </form>

            <ResolveTicketDialog
                open={resolveOpen}
                onOpenChange={setResolveOpen}
                ticket={{
                    id: ticket.id,
                    ticket_number: ticket.ticket_number,
                    title: ticket.title,
                }}
            />
        </AdminLayout>
    );
}
