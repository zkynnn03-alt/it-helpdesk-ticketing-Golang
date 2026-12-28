import GuestLayout from '@/layouts/guest-layout';
import { Head, Link } from '@inertiajs/react';
import { Check, CheckCircle, Copy, PlusCircle, Search } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';

type Props = {
    ticket: {
        ticket_number: string;
        title: string;
        created_at: string;
        reporter_name: string;
    };
};

export default function TicketSuccess({ ticket }: Props) {
    const [copied, setCopied] = useState(false);

    const handleCopy = async () => {
        try {
            await navigator.clipboard.writeText(ticket.ticket_number);
            setCopied(true);
            toast.success('Nomor tiket berhasil disalin ke clipboard');
            setTimeout(() => setCopied(false), 2500);
        } catch {
            toast.error('Nomor tiket belum tersalin', {
                description:
                    'Salin nomor tiket secara manual dari halaman ini.',
            });
        }
    };

    return (
        <GuestLayout>
            <Head title={`Tiket ${ticket.ticket_number} Berhasil Dibuat`} />

            <div className="rounded-2xl border border-[#D9E0E8] bg-white p-6 text-center shadow-sm sm:p-10">
                {/* Success Icon */}
                <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-[#E4F4EE] text-[#176B50]">
                    <CheckCircle className="h-10 w-10" />
                </div>

                <h1 className="text-2xl font-bold text-[#172B4D] sm:text-3xl">
                    Laporan Kendala Berhasil Dicatat!
                </h1>
                <p className="mx-auto mt-2 max-w-md text-sm text-[#526174]">
                    Terima kasih,{' '}
                    <strong className="text-[#172B4D]">
                        {ticket.reporter_name}
                    </strong>
                    . Laporan Anda telah masuk ke antrean tim IT dengan status
                    awal <strong>Open</strong>.
                </p>

                {/* Big Ticket Number Box (Design Brief G-03) */}
                <div className="mx-auto my-8 max-w-md rounded-xl border-2 border-dashed border-[#174A8B]/30 bg-[#F4F6F9] p-6">
                    <span className="mb-1 block text-xs font-semibold tracking-wider text-[#526174] uppercase">
                        Nomor Tiket Anda
                    </span>
                    <div className="my-2 font-mono text-2xl font-extrabold tracking-wider text-[#174A8B] select-all sm:text-3xl">
                        {ticket.ticket_number}
                    </div>
                    <p className="mb-4 text-xs text-[#526174]">
                        Waktu pencatatan: {ticket.created_at}
                    </p>

                    <button
                        type="button"
                        onClick={handleCopy}
                        className={`inline-flex items-center gap-2 rounded-lg px-4 py-2 text-xs font-semibold transition-all ${
                            copied
                                ? 'bg-[#176B50] text-white'
                                : 'border border-[#D9E0E8] bg-white text-[#172B4D] shadow-xs hover:bg-gray-50'
                        }`}
                    >
                        {copied ? (
                            <>
                                <Check className="h-4 w-4" />
                                <span>Nomor Tiket Tersalin!</span>
                            </>
                        ) : (
                            <>
                                <Copy className="h-4 w-4 text-[#174A8B]" />
                                <span>Salin Nomor Tiket</span>
                            </>
                        )}
                    </button>
                </div>

                {/* Actions */}
                <div className="flex flex-col items-center justify-center gap-3 sm:flex-row">
                    <Link
                        href={`/status/${ticket.ticket_number}`}
                        className="inline-flex w-full items-center justify-center gap-2 rounded-lg bg-[#174A8B] px-6 py-2.5 text-sm font-semibold text-white shadow-sm transition-all hover:bg-[#123B70] sm:w-auto"
                    >
                        <Search className="h-4 w-4" />
                        <span>Cek Status Tiket Ini</span>
                    </Link>

                    <Link
                        href="/buat-tiket"
                        className="inline-flex w-full items-center justify-center gap-2 rounded-lg border border-[#D9E0E8] bg-white px-5 py-2.5 text-sm font-medium text-[#172B4D] transition-all hover:bg-gray-50 sm:w-auto"
                    >
                        <PlusCircle className="h-4 w-4 text-[#526174]" />
                        <span>Buat Tiket Lain</span>
                    </Link>
                </div>
            </div>
        </GuestLayout>
    );
}
