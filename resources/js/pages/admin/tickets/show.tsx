import PriorityBadge from '@/components/ui/priority-badge';
import StatusBadge from '@/components/ui/status-badge';
import ResolveTicketDialog from '@/components/admin/resolve-ticket-dialog';
import AdminLayout from '@/layouts/admin-layout';
import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import {
    AlertCircle,
    ArrowLeft,
    Calendar,
    CheckCircle2,
    Clock,
    Edit3,
    FileText,
    History,
    ImageIcon,
    Lock,
    MapPin,
    RotateCcw,
    Shield,
    Tag,
    User,
    UserCheck,
} from 'lucide-react';
import type { SharedProps } from '@/types/ui';

type ProofItem = {
    id: number;
    original_name: string;
    mime_type: string;
    url: string;
};

type HistoryItem = {
    id: number;
    actor_name: string;
    actor_type: string;
    action: string;
    field_changed?: string | null;
    old_value?: string | null;
    new_value?: string | null;
    resolution_notes?: string | null;
    proof?: ProofItem | null;
    created_at: string;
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
        reporter_name: string;
        reporter_department: string;
        reporter_floor?: string | null;
        location?: string | null;
        title: string;
        description: string;
        created_by_name: string;
        created_by_type: string;
        updated_by_name?: string | null;
        pic?: { id: number; name: string } | null;
        resolution_notes?: string | null;
        created_at: string;
        updated_at: string;
        resolved_at?: string | null;
        closed_at?: string | null;
        category?: { id: number; name: string } | null;
        priority?: { id: number; name: string; level: number; color_token: string; color_hex?: string | null } | null;
        status: { id: number; name: string; system_key?: string | null; color_token: string; color_hex?: string | null };
        can_be_resolved: boolean;
        is_resolved: boolean;
        resolution_proof: ProofItem | null;
        histories: HistoryItem[];
    };
    lock: LockInfo;
};

export default function TicketShow({ ticket, lock }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const isSuperadmin = auth?.user?.roles?.includes('Superadmin') ?? false;
    const [resolveOpen, setResolveOpen] = useState(false);

    const isResolvedOrClosed = ticket.is_resolved;

    const canResolve = ticket.can_be_resolved && lock.can_edit;

    const getActionLabel = (history: HistoryItem) => {
        if (history.action === 'ticket_created') {
            return 'Tiket Dibuat';
        }
        if (history.action === 'status_changed') {
            return `Status diubah: ${history.old_value || '-'} → ${history.new_value}`;
        }
        if (history.action === 'pic_assigned') {
            return `PIC diubah: ${history.old_value || '-'} → ${history.new_value}`;
        }
        if (history.action === 'priority_changed') {
            return `Prioritas diubah: ${history.old_value || '-'} → ${history.new_value}`;
        }
        if (history.action === 'note_added') {
            return 'Catatan tindakan teknis ditambahkan';
        }
        if (history.action === 'lock_override') {
            return `Override lock oleh Superadmin: ${history.new_value || history.actor_name}`;
        }
        if (history.action === 'ticket_resolved') {
            return history.proof
                ? 'Tiket diselesaikan dengan bukti foto'
                : 'Tiket diselesaikan tanpa bukti foto';
        }
        if (history.action === 'ticket_reopened') {
            return 'Tiket dibuka kembali oleh Superadmin';
        }
        return history.action;
    };

    return (
        <AdminLayout
            title={`Tiket ${ticket.ticket_number}`}
            headerAction={
                lock.can_edit ? (
                    <Link
                        href={`/admin/tiket/${ticket.id}/edit`}
                        className="inline-flex items-center gap-1.5 px-3.5 py-1.5 text-xs sm:text-sm font-semibold text-white bg-[#174A8B] hover:bg-[#123B70] rounded-lg shadow-xs transition-colors"
                    >
                        {lock.can_take_over ? (
                            <UserCheck className="w-4 h-4" />
                        ) : (
                            <Edit3 className="w-4 h-4" />
                        )}
                        <span>{lock.can_take_over ? 'Ambil Alih Tiket' : 'Tindak Lanjuti / Edit'}</span>
                    </Link>
                ) : lock.can_force_take_over ? (
                    <Link
                        href={`/admin/tiket/${ticket.id}/edit`}
                        title={`Lepas lock ${lock.locked_by?.name ?? 'PIC lain'} untuk menangani tiket ini`}
                        className="inline-flex items-center gap-1.5 rounded-lg bg-[#B42318] px-3.5 py-1.5 text-xs font-semibold text-white shadow-xs transition-colors hover:bg-[#8f1c13] sm:text-sm"
                    >
                        <UserCheck className="w-4 h-4" />
                        <span>Ambil Alih Tiket</span>
                    </Link>
                ) : (
                    <span
                        title={
                            lock.is_locked
                                ? `Sedang ditangani ${lock.locked_by?.name ?? 'PIC lain'} hingga ${lock.expires_at ?? '-'}`
                                : 'Anda tidak memiliki akses untuk memperbarui tiket ini'
                        }
                        className="inline-flex cursor-not-allowed items-center gap-1.5 rounded-lg bg-[#526174]/50 px-3.5 py-1.5 text-xs font-semibold text-white sm:text-sm"
                    >
                        <Lock className="w-4 h-4" />
                        <span>Tiket Terkunci</span>
                    </span>
                )
            }
        >
            <Head title={`Tiket ${ticket.ticket_number} — ${ticket.title}`} />

            <div className="mb-4">
                <Link
                    href="/admin/tiket"
                    className="inline-flex items-center gap-1 text-xs text-[#526174] hover:text-[#174A8B] transition-colors"
                >
                    <ArrowLeft className="w-3.5 h-3.5" />
                    <span>Kembali ke Daftar Tiket</span>
                </Link>
            </div>

            {/* 2-Column Responsive Layout (Design Brief 6: A-04) */}
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                {/* Main Column (2 Cols) */}
                <div className="lg:col-span-2 space-y-6">
                    {/* Header Card */}
                    <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                        <div className="flex flex-wrap items-center justify-between gap-3 pb-4 mb-4 border-b border-[#D9E0E8]">
                            <div className="flex items-center gap-2.5">
                                <span className="font-mono text-base sm:text-lg font-extrabold text-[#174A8B]">
                                    {ticket.ticket_number}
                                </span>
                                <span className="text-xs text-[#526174]">· Dibuat oleh {ticket.created_by_type}</span>
                            </div>

                            <div className="flex items-center gap-2">
                                <StatusBadge
                                    name={ticket.status.name}
                                    colorHex={ticket.status.color_hex}
                                    colorToken={ticket.status.color_token}
                                />
                                <PriorityBadge
                                    name={ticket.priority?.name}
                                    level={ticket.priority?.level}
                                    colorHex={ticket.priority?.color_hex}
                                    colorToken={ticket.priority?.color_token}
                                />
                            </div>
                        </div>

                        <h2 className="text-lg sm:text-xl font-bold text-[#172B4D] mb-3">
                            {ticket.title}
                        </h2>

                        <div className="bg-[#F4F6F9] p-4 rounded-lg text-sm text-[#172B4D] whitespace-pre-line leading-relaxed border border-[#D9E0E8]/70">
                            {ticket.description}
                        </div>
                    </div>

                    {/* Ringkasan Solusi / Penyelesaian (jika ada) */}
                    {(isResolvedOrClosed || ticket.resolution_notes) && (
                        <div className="bg-[#E4F4EE]/60 border border-[#176B50]/30 rounded-xl p-5 shadow-2xs">
                            <div className="flex items-center gap-2 text-[#176B50] font-bold text-sm mb-2">
                                <CheckCircle2 className="w-5 h-5 shrink-0" />
                                <span>Solusi & Ringkasan Penyelesaian</span>
                            </div>
                            {ticket.resolution_notes ? (
                                <p className="text-sm text-[#172B4D] whitespace-pre-line leading-relaxed">
                                    {ticket.resolution_notes}
                                </p>
                            ) : (
                                <p className="text-xs text-[#526174] italic">
                                    Solusi tidak diisi.
                                </p>
                            )}

                            <div className="mt-4">
                                <p className="mb-2 text-[11px] font-semibold tracking-wider text-[#176B50] uppercase">
                                    Bukti Foto
                                </p>
                                {ticket.resolution_proof ? (
                                    <a
                                        href={ticket.resolution_proof.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="block max-w-sm overflow-hidden rounded-lg border border-[#176B50]/30 bg-white"
                                    >
                                        <img
                                            src={ticket.resolution_proof.url}
                                            alt="Bukti foto penyelesaian"
                                            className="max-h-56 w-full object-contain"
                                        />
                                        <span className="block truncate border-t border-[#D9E0E8] px-3 py-1.5 text-[11px] text-[#526174]">
                                            {ticket.resolution_proof.original_name}
                                        </span>
                                    </a>
                                ) : (
                                    <p className="inline-flex items-center gap-1.5 rounded-lg bg-white px-3 py-2 text-xs text-[#526174]">
                                        <ImageIcon className="h-4 w-4" />
                                        Bukti foto tidak tersedia (data lama atau penyelesaian tanpa foto).
                                    </p>
                                )}
                            </div>

                            {ticket.resolved_at && (
                                <p className="text-xs text-[#176B50] mt-3 font-medium">
                                    Diselesaikan pada: {new Date(ticket.resolved_at).toLocaleString('id-ID')}
                                </p>
                            )}
                        </div>
                    )}

                    {/* Riwayat Perubahan & Audit Trail (PRD FR-15 & Design Brief A-09) */}
                    <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 sm:p-6 shadow-2xs">
                        <div className="flex items-center gap-2 mb-4 pb-3 border-b border-[#D9E0E8]">
                            <History className="w-4 h-4 text-[#174A8B]" />
                            <h3 className="text-sm font-bold text-[#172B4D] uppercase tracking-wider">
                                Riwayat Perubahan & Audit Trail
                            </h3>
                        </div>

                        {ticket.histories.length === 0 ? (
                            <p className="text-xs text-[#526174] italic">Belum ada catatan riwayat perubahan.</p>
                        ) : (
                            <div className="relative pl-6 space-y-5 before:absolute before:left-2.5 before:top-2 before:bottom-2 before:w-0.5 before:bg-[#D9E0E8]">
                                {ticket.histories.map((hist) => (
                                    <div key={hist.id} className="relative text-xs">
                                        <div className="absolute -left-6 top-1 w-2.5 h-2.5 rounded-full bg-[#174A8B] ring-4 ring-white" />
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="font-semibold text-[#172B4D]">
                                                {getActionLabel(hist)}
                                            </span>
                                            <span className="text-[11px] text-[#526174]">
                                                {new Date(hist.created_at).toLocaleString('id-ID')}
                                            </span>
                                        </div>
                                        <p className="text-[11px] text-[#526174] mt-0.5">
                                            Oleh: <strong className="text-[#172B4D]">{hist.actor_name}</strong> ({hist.actor_type})
                                        </p>
                                        {hist.action === 'note_added' && hist.new_value && (
                                            <div className="mt-1.5 p-2.5 bg-amber-50/70 border border-amber-200/60 rounded text-[#172B4D] whitespace-pre-line">
                                                {hist.new_value}
                                            </div>
                                        )}
                                        {(hist.action === 'ticket_resolved' || hist.action === 'ticket_reopened') && hist.resolution_notes && (
                                            <div className="mt-1.5 rounded border border-[#D9E0E8] bg-[#F4F6F9] p-2.5 text-[#172B4D] whitespace-pre-line">
                                                {hist.resolution_notes}
                                            </div>
                                        )}
                                        {hist.proof && (
                                            <a
                                                href={hist.proof.url}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="mt-1.5 inline-flex items-center gap-1.5 rounded-lg border border-[#D9E0E8] bg-white px-2 py-1 text-[11px] font-medium text-[#174A8B] hover:bg-[#E8F1FC]"
                                            >
                                                <ImageIcon className="h-3.5 w-3.5" />
                                                {hist.proof.original_name}
                                            </a>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                </div>

                {/* Sidebar Info Panel (1 Col) */}
                <div className="space-y-6">
                    {/* Status & PIC Card */}
                    <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 shadow-2xs space-y-4">
                        <h3 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 border-b border-[#D9E0E8]">
                            Status & Penugasan
                        </h3>

                        <div>
                            <span className="text-[11px] text-[#526174] block mb-1">Status Tiket</span>
                            <StatusBadge
                                name={ticket.status.name}
                                colorHex={ticket.status.color_hex}
                                colorToken={ticket.status.color_token}
                                className="text-xs"
                            />
                        </div>

                        <div>
                            <span className="text-[11px] text-[#526174] block mb-1">Tingkat Prioritas</span>
                            <PriorityBadge
                                name={ticket.priority?.name}
                                level={ticket.priority?.level}
                                colorHex={ticket.priority?.color_hex}
                                colorToken={ticket.priority?.color_token}
                            />
                        </div>

                        <div>
                            <span className="text-[11px] text-[#526174] block mb-1">Petugas IT (PIC)</span>
                            <div className="flex items-center gap-1.5 text-xs font-medium text-[#172B4D]">
                                <UserCheck className="w-4 h-4 text-[#174A8B]" />
                                <span>{ticket.pic?.name || 'Belum ditugaskan'}</span>
                                {lock.is_locked && <Lock className="w-3 h-3 text-[#B54708]" />}
                            </div>
                            {lock.is_locked && (
                                <p className="mt-1 text-[11px] text-[#B54708]">
                                    Terkunci hingga {lock.expires_at}
                                </p>
                            )}
                            {lock.is_expired && ticket.pic && !lock.is_terminal && (
                                <p className="mt-1 text-[11px] text-[#526174]">
                                    Masa lock berakhir {lock.expires_at}; tiket dapat diambil alih.
                                </p>
                            )}
                        </div>

                        <div>
                            <span className="text-[11px] text-[#526174] block mb-1">Kategori Kendala</span>
                            <span className="inline-flex items-center gap-1 text-xs font-medium text-[#172B4D]">
                                <Tag className="w-3.5 h-3.5 text-[#526174]" />
                                {ticket.category?.name || 'Tidak terkategori'}
                            </span>
                        </div>

                        <div className="space-y-2 border-t border-[#D9E0E8] pt-3">
                            {canResolve && (
                                <button
                                    type="button"
                                    onClick={() => setResolveOpen(true)}
                                    className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#16A34A] px-3 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#128a3f]"
                                >
                                    <CheckCircle2 className="h-3.5 w-3.5" />
                                    <span>Selesaikan Tiket</span>
                                </button>
                            )}

                            {lock.can_edit ? (
                                <Link
                                    href={`/admin/tiket/${ticket.id}/edit`}
                                    className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-3 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#123B70]"
                                >
                                    <Edit3 className="h-3.5 w-3.5" />
                                    <span>Perbarui Status & PIC</span>
                                </Link>
                            ) : lock.can_force_take_over ? (
                                <Link
                                    href={`/admin/tiket/${ticket.id}/edit`}
                                    className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg bg-[#B42318] px-3 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#8f1c13]"
                                >
                                    <UserCheck className="h-3.5 w-3.5" />
                                    <span>Ambil Alih &amp; Lepas Lock</span>
                                </Link>
                            ) : (
                                !canResolve && (
                                    <span className="inline-flex w-full cursor-not-allowed items-center justify-center gap-1.5 rounded-lg bg-[#526174]/40 px-3 py-2 text-xs font-semibold text-white">
                                        <Lock className="h-3.5 w-3.5" />
                                        <span>Tiket Terkunci</span>
                                    </span>
                                )
                            )}

                            {isResolvedOrClosed && isSuperadmin && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        if (
                                            window.confirm(
                                                'Buka kembali tiket ini? Status akan berubah menjadi In Progress.',
                                            )
                                        ) {
                                            router.post(
                                                `/admin/tiket/${ticket.id}/buka-kembali`,
                                                {},
                                                { preserveScroll: true },
                                            );
                                        }
                                    }}
                                    className="inline-flex w-full items-center justify-center gap-1.5 rounded-lg border border-[#D9E0E8] px-3 py-2 text-xs font-semibold text-[#526174] transition-colors hover:bg-gray-50"
                                >
                                    <RotateCcw className="h-3.5 w-3.5" />
                                    <span>Buka Kembali Tiket</span>
                                </button>
                            )}
                        </div>
                    </div>

                    {/* Pelapor & Lokasi Card */}
                    <div className="bg-white rounded-xl border border-[#D9E0E8] p-5 shadow-2xs space-y-3 text-xs">
                        <h3 className="text-xs font-bold text-[#172B4D] uppercase tracking-wider pb-2 border-b border-[#D9E0E8]">
                            Informasi Pelapor
                        </h3>

                        <div>
                            <span className="text-[11px] text-[#526174] block">Nama Pelapor</span>
                            <span className="font-semibold text-[#172B4D]">{ticket.reporter_name}</span>
                        </div>

                        <div>
                            <span className="text-[11px] text-[#526174] block">Departemen / Bagian</span>
                            <span className="text-[#172B4D]">{ticket.reporter_department}</span>
                        </div>

                        {ticket.reporter_floor && (
                            <div>
                                <span className="text-[11px] text-[#526174] block">Lantai / Gedung</span>
                                <span className="text-[#172B4D]">{ticket.reporter_floor}</span>
                            </div>
                        )}

                        {ticket.location && (
                            <div>
                                <span className="text-[11px] text-[#526174] block">Ruangan / Meja</span>
                                <span className="text-[#172B4D]">{ticket.location}</span>
                            </div>
                        )}

                        <div className="pt-2 border-t border-gray-100">
                            <span className="text-[11px] text-[#526174] block">Waktu Dibuat</span>
                            <span className="text-[#172B4D] font-mono text-[11px]">{ticket.created_at}</span>
                        </div>

                        {ticket.updated_by_name && (
                            <div>
                                <span className="text-[11px] text-[#526174] block">Terakhir Diperbarui Oleh</span>
                                <span className="text-[#172B4D]">{ticket.updated_by_name}</span>
                            </div>
                        )}
                    </div>
                </div>
            </div>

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
