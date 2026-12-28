import StatusBadge from '@/components/ui/status-badge';
import GuestLayout from '@/layouts/guest-layout';
import { Head, Link } from '@inertiajs/react';
import { ArrowLeft, Calendar } from 'lucide-react';

type Props = {
    ticket: {
        ticket_number: string;
        title: string;
        status: {
            name?: string | null;
            system_key?: string | null;
            color_token?: string | null;
            color_hex?: string | null;
        };
        created_at: string;
        resolved_at?: string | null;
    };
};

export default function TicketStatus({ ticket }: Props) {
    return (
        <GuestLayout>
            <Head title={`Status Tiket ${ticket.ticket_number}`} />

            <div className="mb-6 flex items-center justify-between">
                <Link
                    href="/cek-status"
                    className="inline-flex items-center gap-1.5 text-xs font-medium text-[#526174] transition-colors hover:text-[#174A8B]"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Cari Nomor Tiket Lain</span>
                </Link>
                <Link
                    href="/"
                    className="text-xs text-[#526174] hover:text-[#174A8B]"
                >
                    Beranda
                </Link>
            </div>

            {/* Main Ticket Card */}
            <div className="overflow-hidden rounded-xl border border-[#D9E0E8] bg-white shadow-xs">
                {/* Header Banner */}
                <div className="flex flex-col justify-between gap-4 border-b border-[#D9E0E8] bg-gradient-to-r from-slate-50 to-white p-6 sm:flex-row sm:items-center">
                    <div>
                        <span className="text-xs font-semibold tracking-wider text-[#526174] uppercase">
                            Nomor Tiket
                        </span>
                        <h1 className="font-mono text-xl font-bold text-[#174A8B] sm:text-2xl">
                            {ticket.ticket_number}
                        </h1>
                    </div>

                    <div className="flex flex-col sm:items-end">
                        <span className="mb-1 text-xs font-medium text-[#526174]">
                            Status Terkini:
                        </span>
                        <StatusBadge
                            name={ticket.status.name}
                            colorHex={ticket.status.color_hex}
                            colorToken={ticket.status.color_token}
                            className="px-3 py-1 text-sm"
                        />
                    </div>
                </div>

                {/* Content */}
                <div className="p-6">
                    <div>
                        <h2 className="mb-2 text-base font-bold text-[#172B4D]">
                            {ticket.title}
                        </h2>
                    </div>

                    {/* Metadata Grid */}
                    <div className="grid grid-cols-1 gap-4 border-t border-[#D9E0E8] pt-4 text-xs sm:grid-cols-2">
                        <div className="flex items-center gap-2.5 text-[#526174]">
                            <Calendar className="h-4 w-4 text-[#174A8B]" />
                            <span>
                                Dibuat pada:{' '}
                                <strong className="text-[#172B4D]">
                                    {ticket.created_at}
                                </strong>
                            </span>
                        </div>

                        {ticket.resolved_at && (
                            <div className="flex items-center gap-2.5 text-[#526174]">
                                <Calendar className="h-4 w-4 text-[#176B50]" />
                                <span>
                                    Diselesaikan pada:{' '}
                                    <strong className="text-[#172B4D]">
                                        {ticket.resolved_at}
                                    </strong>
                                </span>
                            </div>
                        )}
                    </div>
                </div>
            </div>
        </GuestLayout>
    );
}
