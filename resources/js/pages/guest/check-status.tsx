import StatusBadge from '@/components/ui/status-badge';
import GuestLayout from '@/layouts/guest-layout';
import { AlertCircle, ArrowLeft, Search, Ticket } from 'lucide-react';
import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

type SearchType = 'ticket_number' | 'reporter_name';

type TicketItem = {
    id: number;
    ticket_number: string;
    title: string;
    created_at: string;
    status: {
        name?: string | null;
        color_token?: string | null;
    } | null;
};

type PaginationLink = {
    url?: string | null;
    label: string;
    active: boolean;
};

type Props = {
    search: {
        type: SearchType;
        term: string;
    };
    tickets: {
        data: TicketItem[];
        links: PaginationLink[];
        total: number;
        from: number | null;
        to: number | null;
    } | null;
};

export default function CheckStatus({ search, tickets }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        search_type: search.type,
        search_term: search.term,
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        post('/cek-status');
    };

    const isReporterSearch =
        search.type === 'reporter_name' && search.term !== '';

    return (
        <GuestLayout>
            <Head title="Cek Status Tiket" />

            <div className="landing-enter landing-enter-delay-1 mb-6">
                <Link
                    href="/"
                    className="mb-3 inline-flex items-center gap-1.5 text-xs font-medium text-[#526174] transition-colors hover:text-[#174A8B]"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Kembali ke Beranda</span>
                </Link>
                <h1 className="text-2xl font-bold tracking-tight text-[#172B4D]">
                    Cek Status Penanganan Tiket
                </h1>
                <p className="mt-1 text-sm text-[#526174]">
                    Cari tiket menggunakan nomor tiket atau nama pelapor.
                </p>
            </div>

            <div className="landing-enter landing-enter-delay-2 rounded-xl border border-[#D9E0E8] bg-white p-6 shadow-xs sm:p-8">
                <form onSubmit={handleSubmit} className="space-y-5">
                    <fieldset className="space-y-2">
                        <legend className="block text-xs font-semibold text-[#172B4D]">
                            Cari berdasarkan
                        </legend>
                        <div className="flex flex-wrap gap-2">
                            {(
                                [
                                    ['ticket_number', 'Nomor Tiket'],
                                    ['reporter_name', 'Nama Pelapor'],
                                ] as const
                            ).map(([type, label]) => (
                                <label
                                    key={type}
                                    className={`inline-flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-sm transition-colors ${
                                        data.search_type === type
                                            ? 'border-[#174A8B] bg-[#E8F1FC] text-[#174A8B]'
                                            : 'border-[#D9E0E8] text-[#526174] hover:border-[#174A8B]'
                                    }`}
                                >
                                    <input
                                        type="radio"
                                        name="search_type"
                                        value={type}
                                        checked={data.search_type === type}
                                        onChange={() =>
                                            setData('search_type', type)
                                        }
                                        className="accent-[#174A8B]"
                                    />
                                    {label}
                                </label>
                            ))}
                        </div>
                    </fieldset>

                    <div className="space-y-2">
                        <label
                            htmlFor="search_term"
                            className="block text-xs font-semibold text-[#172B4D]"
                        >
                            {data.search_type === 'ticket_number'
                                ? 'Nomor Tiket'
                                : 'Nama Pelapor'}{' '}
                            <span className="text-[#B42318]">*</span>
                        </label>
                        <div className="relative">
                            <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5 text-[#526174]">
                                {data.search_type === 'ticket_number' ? (
                                    <Ticket className="h-5 w-5" />
                                ) : (
                                    <Search className="h-5 w-5" />
                                )}
                            </div>
                            <input
                                id="search_term"
                                type="text"
                                required
                                autoFocus
                                maxLength={100}
                                value={data.search_term}
                                onChange={(e) =>
                                    setData('search_term', e.target.value)
                                }
                                placeholder={
                                    data.search_type === 'ticket_number'
                                        ? 'Contoh: TKT-20261014-0001'
                                        : 'Contoh: Budi Santoso'
                                }
                                className={`h-12 w-full rounded-lg border bg-white pr-4 pl-11 text-base transition-all focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none ${
                                    errors.search_term
                                        ? 'border-[#B42318] focus:border-[#B42318]'
                                        : 'border-[#D9E0E8] focus:border-[#174A8B]'
                                }`}
                                aria-invalid={!!errors.search_term}
                                aria-describedby={
                                    errors.search_term
                                        ? 'search_term-error'
                                        : undefined
                                }
                            />
                        </div>

                        {errors.search_term && (
                            <div
                                id="search_term-error"
                                className="flex items-center gap-2 rounded-lg border border-red-200 bg-red-50 p-3 text-xs text-[#B42318]"
                            >
                                <AlertCircle className="h-4 w-4 shrink-0" />
                                <span>{errors.search_term}</span>
                            </div>
                        )}

                        <p className="text-xs text-[#526174]">
                            {data.search_type === 'ticket_number' ? (
                                <>
                                    Format nomor tiket diawali dengan{' '}
                                    <code className="rounded bg-gray-100 px-1 py-0.5 font-mono text-[#172B4D]">
                                        TKT-YYYYMMDD-XXXX
                                    </code>
                                    .
                                </>
                            ) : (
                                'Pencarian nama pelapor dapat menggunakan nama lengkap atau sebagian nama.'
                            )}
                        </p>
                    </div>

                    <button
                        type="submit"
                        disabled={processing || !data.search_term.trim()}
                        className="interactive-hover inline-flex h-11 w-full items-center justify-center gap-2 rounded-lg bg-[#174A8B] px-6 text-sm font-semibold text-white shadow-xs transition-all hover:bg-[#123B70] disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        {processing ? (
                            <span>Mencari Tiket...</span>
                        ) : (
                            <>
                                <Search className="h-4 w-4" />
                                <span>Cari Status Tiket</span>
                            </>
                        )}
                    </button>
                </form>
            </div>

            {isReporterSearch && tickets && (
                <section className="landing-enter landing-enter-delay-3 mt-6 overflow-hidden rounded-xl border border-[#D9E0E8] bg-white shadow-xs">
                    {tickets.data.length === 0 ? (
                        <div className="p-8 text-center text-[#526174]">
                            <Ticket className="mx-auto mb-3 h-10 w-10 text-gray-300" />
                            <h2 className="text-sm font-semibold text-[#172B4D]">
                                Tiket tidak ditemukan
                            </h2>
                            <p className="mt-1 text-xs">
                                Tidak ditemukan tiket untuk nama pelapor{' '}
                                <strong>{search.term}</strong>.
                            </p>
                        </div>
                    ) : (
                        <>
                            <div className="border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
                                Menampilkan{' '}
                                <strong>
                                    {tickets.from || 0} - {tickets.to || 0}
                                </strong>{' '}
                                dari <strong>{tickets.total}</strong> tiket
                                untuk <strong>{search.term}</strong>
                            </div>
                            <div className="divide-y divide-[#D9E0E8]/70">
                                {tickets.data.map((ticket) => (
                                    <Link
                                        key={ticket.id}
                                        href={`/status/${ticket.ticket_number}`}
                                        className="block p-4 transition-colors hover:bg-gray-50"
                                    >
                                        <div className="mb-1 flex flex-wrap items-center gap-2">
                                            <span className="font-mono text-xs font-bold text-[#174A8B]">
                                                {ticket.ticket_number}
                                            </span>
                                            {ticket.status && (
                                                <StatusBadge
                                                    name={ticket.status.name}
                                                    colorToken={
                                                        ticket.status
                                                            .color_token
                                                    }
                                                />
                                            )}
                                        </div>
                                        <h2 className="truncate text-sm font-semibold text-[#172B4D]">
                                            {ticket.title}
                                        </h2>
                                        <p className="mt-1 text-xs text-[#526174]">
                                            Dibuat pada{' '}
                                            {new Date(
                                                ticket.created_at,
                                            ).toLocaleString('id-ID')}
                                        </p>
                                    </Link>
                                ))}
                            </div>
                            {tickets.links.length > 3 && (
                                <nav
                                    aria-label="Halaman hasil pencarian"
                                    className="flex flex-wrap justify-center gap-1 border-t border-[#D9E0E8] p-3"
                                >
                                    {tickets.links.map((link, index) =>
                                        link.url ? (
                                            <Link
                                                key={index}
                                                href={link.url}
                                                className={`rounded px-3 py-1.5 text-xs ${
                                                    link.active
                                                        ? 'bg-[#174A8B] text-white'
                                                        : 'text-[#526174] hover:bg-[#E8F1FC]'
                                                }`}
                                            >
                                                {link.label.includes('Previous')
                                                    ? 'Sebelumnya'
                                                    : link.label.includes(
                                                            'Next',
                                                        )
                                                      ? 'Berikutnya'
                                                      : link.label.replace(
                                                            /<[^>]*>/g,
                                                            '',
                                                        )}
                                            </Link>
                                        ) : (
                                            <span
                                                key={index}
                                                className="rounded px-3 py-1.5 text-xs text-gray-400"
                                            >
                                                {link.label.includes('Previous')
                                                    ? 'Sebelumnya'
                                                    : link.label.includes(
                                                            'Next',
                                                        )
                                                      ? 'Berikutnya'
                                                      : link.label.replace(
                                                            /<[^>]*>/g,
                                                            '',
                                                        )}
                                            </span>
                                        ),
                                    )}
                                </nav>
                            )}
                        </>
                    )}
                </section>
            )}
        </GuestLayout>
    );
}
