import GuestLayout from '@/layouts/guest-layout';
import { Head, Link } from '@inertiajs/react';
import { ChevronRight, Laptop, PlusCircle, Search } from 'lucide-react';

export default function Home() {
    return (
        <GuestLayout>
            <Head title="Pusat Bantuan IT Helpdesk" />

            {/* Hero / Introduction */}
            <div className="landing-enter landing-enter-delay-1 mb-10 pt-4 text-center">
                <span className="mb-3 inline-flex items-center gap-1.5 rounded-full bg-[#E8F1FC] px-3 py-1 text-xs font-medium text-[#174A8B]">
                    <Laptop className="landing-icon-motion h-3.5 w-3.5" />
                    Layanan IT Internal Perusahaan
                </span>
                <h1 className="text-2xl font-bold tracking-tight text-[#172B4D] sm:text-3xl">
                    Pusat Bantuan & Layanan IT Helpdesk
                </h1>
                <p className="mx-auto mt-2 max-w-xl text-sm text-[#526174] sm:text-base">
                    Laporkan kendala perangkat keras, jaringan, sistem, atau
                    akun Anda dengan cepat dan terstruktur tanpa perlu login.
                </p>
            </div>

            {/* 2 Action Cards (Design Brief G-01) */}
            <div className="mb-10 grid grid-cols-1 gap-5 md:grid-cols-2">
                {/* Primary Action Card: Buat Tiket */}
                <Link
                    href="/buat-tiket"
                    className="landing-enter landing-enter-delay-2 motion-card group relative flex flex-col rounded-xl border-2 border-[#174A8B] bg-white p-6 text-left shadow-sm transition-all hover:border-[#123B70] hover:shadow-md"
                >
                    <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-lg bg-[#E8F1FC] text-[#174A8B] transition-transform group-hover:scale-105">
                        <PlusCircle className="h-6 w-6" />
                    </div>
                    <h2 className="flex items-center justify-between text-lg font-bold text-[#172B4D] group-hover:text-[#174A8B]">
                        Buat Tiket Kendala
                        <ChevronRight className="h-5 w-5 text-[#174A8B] transition-transform group-hover:translate-x-1" />
                    </h2>
                    <p className="mt-2 text-sm text-[#526174]">
                        Laporkan kendala teknis atau ajukan permintaan layanan
                        IT baru. Dapatkan nomor tiket langsung setelah
                        pengiriman.
                    </p>
                    <div className="mt-4 flex items-center gap-2 border-t border-gray-100 pt-3 text-xs font-semibold text-[#174A8B]">
                        <span>Mulai isi formulir</span>
                        <span>&rarr;</span>
                    </div>
                </Link>

                {/* Secondary Action Card: Cek Status */}
                <Link
                    href="/cek-status"
                    className="landing-enter landing-enter-delay-3 motion-card group relative flex flex-col rounded-xl border border-[#D9E0E8] bg-white p-6 text-left shadow-sm transition-all hover:border-[#174A8B] hover:shadow-md"
                >
                    <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-lg bg-gray-100 text-[#526174] transition-transform group-hover:scale-105 group-hover:bg-[#E8F1FC] group-hover:text-[#174A8B]">
                        <Search className="h-6 w-6" />
                    </div>
                    <h2 className="flex items-center justify-between text-lg font-bold text-[#172B4D] group-hover:text-[#174A8B]">
                        Cek Status Tiket
                        <ChevronRight className="h-5 w-5 text-[#526174] transition-transform group-hover:translate-x-1 group-hover:text-[#174A8B]" />
                    </h2>
                    <p className="mt-2 text-sm text-[#526174]">
                        Periksa progres penanganan tiket menggunakan nomor tiket
                        atau nama pelapor tanpa perlu menelepon tim IT.
                    </p>
                    <div className="mt-4 flex items-center gap-2 border-t border-gray-100 pt-3 text-xs font-semibold text-[#526174] group-hover:text-[#174A8B]">
                        <span>Cari tiket</span>
                        <span>&rarr;</span>
                    </div>
                </Link>
            </div>
        </GuestLayout>
    );
}
