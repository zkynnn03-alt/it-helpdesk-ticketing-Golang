import PriorityBadge from '@/components/ui/priority-badge';
import StatusBadge from '@/components/ui/status-badge';
import AdminLayout from '@/layouts/admin-layout';
import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import {
    AlertCircle,
    AlertOctagon,
    ArrowRight,
    CheckCircle2,
    Clock,
    FolderKanban,
    Hourglass,
    Inbox,
    PlusCircle,
    Ticket as TicketIcon,
    Users,
} from 'lucide-react';
import {
    darkenHex,
    hexToRgba,
    resolveStatusColor,
} from '@/lib/colors';
import type { SharedProps } from '@/types/ui';

type MetricProps = {
    total: number;
    open: number;
    in_progress: number;
    waiting: number;
    resolved: number;
    unresolved: number;
    urgent: number;
};

type CategoryCount = {
    name: string;
    count: number;
};

type TicketItem = {
    id: number;
    ticket_number: string;
    title: string;
    reporter_name: string;
    reporter_department: string;
    created_at: string;
    category?: { name: string } | null;
    priority?: {
        name: string;
        level: number;
        color_token: string;
        color_hex?: string | null;
    } | null;
    status: { name: string; color_token: string; color_hex?: string | null };
};

type ItTeamMember = {
    id: number;
    name: string;
    role: string;
    total_handled: number;
    in_progress: number;
    waiting: number;
    resolved: number;
};

type WorkflowStatus = {
    name: string;
    color_hex: string;
};

type Props = {
    metrics: MetricProps;
    categoryBreakdown: CategoryCount[];
    urgentTickets: TicketItem[];
    itTeam: ItTeamMember[];
    workflowStatuses?: Record<string, WorkflowStatus>;
};

export default function Dashboard({
    metrics,
    categoryBreakdown,
    urgentTickets,
    itTeam,
    workflowStatuses = {},
}: Props) {
    const { appearance } = usePage<SharedProps>().props;
    const statusColors = appearance?.colors?.status;
    const colorFor = (name: string) =>
        resolveStatusColor(name, statusColors?.[name]);

    const workflowLabel = (key: string, fallback: string) =>
        workflowStatuses[key]?.name ?? fallback;

    const workflowColor = (key: string, fallbackName: string) =>
        workflowStatuses[key]?.color_hex ?? colorFor(fallbackName);

    const metricCards = [
        {
            label: 'Total',
            value: metrics.total,
            hint: 'Semua laporan',
            icon: TicketIcon,
            color: '#526174',
        },
        {
            label: workflowLabel('open', 'Open'),
            value: metrics.open,
            hint: 'Perlu triase/tindak',
            icon: Inbox,
            color: workflowColor('open', 'Open'),
        },
        {
            label: workflowLabel('in_progress', 'In Progress'),
            value: metrics.in_progress,
            hint: 'Sedang dikerjakan',
            icon: Clock,
            color: workflowColor('in_progress', 'In Progress'),
        },
        {
            label: workflowLabel('waiting', 'Waiting'),
            value: metrics.waiting,
            hint: 'Menunggu info/vendor',
            icon: Hourglass,
            color: workflowColor('waiting', 'Waiting'),
        },
        {
            label: workflowLabel('resolved', 'Resolved'),
            value: metrics.resolved,
            hint: 'Tiket selesai',
            icon: CheckCircle2,
            color: workflowColor('resolved', 'Resolved'),
        },
        {
            label: 'Unresolved',
            value: metrics.unresolved,
            hint: 'Tiket belum terselesaikan',
            icon: AlertCircle,
            color: '#EA580C',
        },
        {
            label: 'Mendesak',
            value: metrics.urgent,
            hint: 'High / Critical aktif',
            icon: AlertOctagon,
            color: '#DC2626',
        },
    ];

    useEffect(() => {
        let isReloading = false;
        const interval = window.setInterval(() => {
            if (isReloading || document.visibilityState === 'hidden') {
                return;
            }
            isReloading = true;
            router.reload({
                showProgress: false,
                onFinish: () => {
                    isReloading = false;
                },
            });
        }, 15000);
        return () => window.clearInterval(interval);
    }, []);

    return (
        <AdminLayout title="Dashboard IT Helpdesk">
            <Head title="Dashboard Superadmin" />

            {/* Row 1: Metric Cards */}
            <div className="mb-6 grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-3 xl:grid-cols-4">
                {metricCards.map((card) => (
                    <div
                        key={card.label}
                        className="flex h-full min-w-0 flex-col justify-between gap-4 rounded-xl border p-5 shadow-2xs"
                        style={{
                            borderColor: hexToRgba(card.color, 0.35),
                            backgroundColor: hexToRgba(card.color, 0.06),
                        }}
                    >
                        <div className="flex items-start justify-between gap-3">
                            <span
                                className="min-w-0 text-xs leading-snug font-semibold tracking-wider break-words uppercase"
                                style={{ color: darkenHex(card.color, 0.2) }}
                            >
                                {card.label}
                            </span>
                            <span
                                aria-hidden
                                className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
                                style={{
                                    backgroundColor: hexToRgba(card.color, 0.15),
                                    color: darkenHex(card.color, 0.2),
                                }}
                            >
                                <card.icon className="h-4 w-4" />
                            </span>
                        </div>
                        <div>
                            <p
                                className="text-3xl leading-none font-bold tabular-nums sm:text-4xl"
                                style={{
                                    color: darkenHex(card.color, 0.25),
                                }}
                            >
                                {card.value}
                            </p>
                            <p
                                className="mt-2 text-xs leading-snug"
                                style={{
                                    color: darkenHex(card.color, 0.15),
                                }}
                            >
                                {card.hint}
                            </p>
                        </div>
                    </div>
                ))}
            </div>

            {/* Tim IT */}
            {itTeam.length > 0 && (
                <div className="mb-6">
                    <div className="flex items-center justify-between mb-4 pb-2 border-b border-[#D9E0E8]">
                        <div className="flex items-center gap-2">
                            <Users className="w-4 h-4 text-[#174A8B]" />
                            <h2 className="text-sm font-bold text-[#172B4D] uppercase tracking-wider">
                                Tim IT
                            </h2>
                        </div>
                        <span className="text-xs text-[#526174]">Ringkasan penanganan tiket per petugas</span>
                    </div>
                    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                        {itTeam.map((member) => (
                            <div
                                key={member.id}
                                className="bg-white p-4 rounded-xl border border-[#D9E0E8] shadow-2xs"
                            >
                                <div className="flex items-center justify-between mb-3">
                                    <div>
                                        <p className="text-sm font-semibold text-[#172B4D]">
                                            {member.name}
                                        </p>
                                        <p className="text-[10px] text-[#526174] uppercase tracking-wider">
                                            {member.role}
                                        </p>
                                    </div>
                                    <div className="text-right">
                                        <p className="text-2xl font-bold text-[#174A8B]">
                                            {member.total_handled}
                                        </p>
                                        <p className="text-[10px] text-[#526174]">
                                            Pernah ditangani
                                        </p>
                                    </div>
                                </div>
                                <div className="space-y-2 text-xs">
                                    {[
                                        {
                                            label: workflowLabel('in_progress', 'In Progress'),
                                            value: member.in_progress,
                                            color: workflowColor('in_progress', 'In Progress'),
                                        },
                                        {
                                            label: workflowLabel('waiting', 'Waiting'),
                                            value: member.waiting,
                                            color: workflowColor('waiting', 'Waiting'),
                                        },
                                        {
                                            label: workflowLabel('resolved', 'Resolved'),
                                            value: member.resolved,
                                            color: workflowColor('resolved', 'Resolved'),
                                        },
                                    ].map((row) => (
                                        <div
                                            key={row.label}
                                            className="flex items-center justify-between rounded-lg px-2 py-1.5"
                                            style={{
                                                backgroundColor: hexToRgba(
                                                    row.color,
                                                    0.12,
                                                ),
                                            }}
                                        >
                                            <span
                                                className="font-medium"
                                                style={{
                                                    color: darkenHex(
                                                        row.color,
                                                        0.3,
                                                    ),
                                                }}
                                            >
                                                {row.label}
                                            </span>
                                            <span
                                                className="font-semibold"
                                                style={{
                                                    color: darkenHex(
                                                        row.color,
                                                        0.3,
                                                    ),
                                                }}
                                            >
                                                {row.value}
                                            </span>
                                        </div>
                                    ))}
                                </div>
                                <Link
                                    href={`/admin/tiket?pic_id=${member.id}`}
                                    className="w-full inline-flex items-center justify-center gap-1.5 py-2 px-3 text-xs font-semibold text-[#174A8B] hover:bg-[#E8F1FC] rounded-lg transition-colors border border-[#174A8B]/20"
                                >
                                    <ArrowRight className="w-3 h-3" />
                                    <span>Lihat Tiket</span>
                                </Link>
                            </div>
                        ))}
                    </div>
                </div>
            )}

            {/* Row 2: Main Operational View */}
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                {/* Antrean Tiket Butuh Perhatian (2 Columns) */}
                <div className="lg:col-span-2 bg-white rounded-xl border border-[#D9E0E8] shadow-2xs overflow-hidden">
                    <div className="p-4 sm:p-5 border-b border-[#D9E0E8] flex items-center justify-between">
                        <div>
                            <h2 className="text-sm font-bold text-[#172B4D] uppercase tracking-wider">
                                Antrean Tiket Perlu Perhatian
                            </h2>
                            <p className="text-xs text-[#526174]">
                                Tiket berstatus Open atau berprioritas High/Critical yang masih aktif.
                            </p>
                        </div>
                        <Link
                            href="/admin/tiket"
                            className="inline-flex items-center gap-1 text-xs font-semibold text-[#174A8B] hover:underline"
                        >
                            <span>Lihat Semua Tiket</span>
                            <ArrowRight className="w-3.5 h-3.5" />
                        </Link>
                    </div>

                    {urgentTickets.length === 0 ? (
                        <div className="p-10 text-center text-[#526174]">
                            <CheckCircle2 className="w-10 h-10 text-[#176B50] mx-auto mb-2" />
                            <p className="font-semibold text-sm text-[#172B4D]">Tidak ada tiket mendesak!</p>
                            <p className="text-xs mt-1">Semua tiket prioritas tinggi sudah ditangani atau belum ada tiket baru.</p>
                        </div>
                    ) : (
                        <div className="divide-y divide-gray-100">
                            {urgentTickets.map((ticket) => (
                                <Link
                                    key={ticket.id}
                                    href={`/admin/tiket/${ticket.id}`}
                                    className="p-4 hover:bg-gray-50 flex flex-col sm:flex-row sm:items-center justify-between gap-3 transition-colors block"
                                >
                                    <div className="min-w-0 flex-1">
                                        <div className="flex items-center gap-2 mb-1 flex-wrap">
                                            <span className="font-mono text-xs font-bold text-[#174A8B]">
                                                {ticket.ticket_number}
                                            </span>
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
                                        <h3 className="text-sm font-semibold text-[#172B4D] truncate">
                                            {ticket.title}
                                        </h3>
                                        <p className="text-xs text-[#526174] mt-0.5">
                                            Pelapor: <span className="text-[#172B4D] font-medium">{ticket.reporter_name}</span> ({ticket.reporter_department})
                                            {ticket.category && ` · ${ticket.category.name}`}
                                        </p>
                                    </div>
                                    <div className="text-xs text-[#526174] sm:text-right shrink-0">
                                        <span className="font-medium text-[#174A8B] flex items-center sm:justify-end gap-1">
                                            <span>Buka Detail</span>
                                            <ArrowRight className="w-3.5 h-3.5" />
                                        </span>
                                    </div>
                                </Link>
                            ))}
                        </div>
                    )}
                </div>

                {/* Ringkasan Kategori Kendala (1 Column) */}
                <div className="bg-white rounded-xl border border-[#D9E0E8] shadow-2xs p-5 flex flex-col">
                    <div className="flex items-center justify-between mb-4 pb-2 border-b border-[#D9E0E8]">
                        <div className="flex items-center gap-2">
                            <FolderKanban className="w-4 h-4 text-[#174A8B]" />
                            <h2 className="text-sm font-bold text-[#172B4D] uppercase tracking-wider">
                                Kategori Kendala
                            </h2>
                        </div>
                        <span className="text-xs text-[#526174]">Total Tiket</span>
                    </div>

                    <div className="space-y-3 flex-1">
                        {categoryBreakdown.map((cat) => {
                            const percent = metrics.total > 0 ? Math.round((cat.count / metrics.total) * 100) : 0;
                            return (
                                <div key={cat.name} className="space-y-1">
                                    <div className="flex items-center justify-between text-xs">
                                        <span className="font-medium text-[#172B4D]">{cat.name}</span>
                                        <span className="text-[#526174] font-semibold">
                                            {cat.count} <span className="font-normal text-[10px]">({percent}%)</span>
                                        </span>
                                    </div>
                                    <div className="w-full bg-gray-100 rounded-full h-2 overflow-hidden">
                                        <div
                                            className="bg-[#174A8B] h-2 rounded-full transition-all"
                                            style={{ width: `${percent}%` }}
                                        />
                                    </div>
                                </div>
                            );
                        })}
                    </div>

                    <div className="mt-6 pt-4 border-t border-[#D9E0E8]">
                        <Link
                            href="/admin/tiket/buat"
                            className="w-full inline-flex items-center justify-center gap-2 py-2 px-3 text-xs font-semibold text-white bg-[#174A8B] hover:bg-[#123B70] rounded-lg shadow-xs transition-colors"
                        >
                            <PlusCircle className="w-4 h-4" />
                            <span>Catat Laporan Masuk Baru</span>
                        </Link>
                    </div>
                </div>
            </div>
        </AdminLayout>
    );
}
