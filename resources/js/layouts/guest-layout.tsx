import { Link } from '@inertiajs/react';
import { LifeBuoy, PlusCircle, Search } from 'lucide-react';
import { useFlashToast } from '@/hooks/use-flash-toast';
import type { PropsWithChildren } from 'react';

export default function GuestLayout({ children }: PropsWithChildren) {
    useFlashToast();

    return (
        <div className="guest-layout page-motion flex min-h-screen flex-col bg-[#F4F6F9] text-[#172B4D] antialiased">
            {/* Header */}
            <header className="sticky top-0 z-30 border-b border-[#D9E0E8] bg-white shadow-xs">
                <div className="mx-auto flex h-16 max-w-5xl items-center justify-between px-4 sm:px-6">
                    <Link
                        href="/"
                        className="brand-link flex items-center gap-2.5 font-semibold text-[#174A8B] transition-opacity hover:opacity-90"
                    >
                        <div className="brand-mark flex h-9 w-9 items-center justify-center rounded-lg bg-[#174A8B] text-white shadow-xs">
                            <LifeBuoy className="h-5 w-5" />
                        </div>
                        <div className="flex flex-col">
                            <span className="text-base font-bold tracking-tight text-[#174A8B]">
                                IT Helpdesk
                            </span>
                            <span className="-mt-1 text-xs font-normal text-[#526174]">
                                Internal Ticketing
                            </span>
                        </div>
                    </Link>

                    <nav className="flex items-center gap-2 sm:gap-4">
                        <Link
                            href="/cek-status"
                            className="interactive-hover inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium text-[#526174] transition-colors hover:bg-[#E8F1FC] hover:text-[#174A8B]"
                        >
                            <Search className="h-4 w-4" />
                            <span>Cek Status</span>
                        </Link>
                        <Link
                            href="/buat-tiket"
                            className="interactive-hover inline-flex items-center gap-1.5 rounded-md bg-[#174A8B] px-3.5 py-1.5 text-sm font-medium text-white shadow-xs transition-colors hover:bg-[#123B70]"
                        >
                            <PlusCircle className="h-4 w-4" />
                            <span>Buat Tiket</span>
                        </Link>
                    </nav>
                </div>
            </header>

            {/* Main Content Area */}
            <main className="flex-1 px-4 py-8 sm:px-6">
                <div className="mx-auto max-w-3xl">{children}</div>
            </main>

            {/* Footer */}
            <footer className="border-t border-[#D9E0E8] bg-white py-6 text-center text-xs text-[#526174]">
                <div className="mx-auto flex max-w-5xl flex-col items-center justify-between gap-3 px-4 sm:flex-row">
                    <p>Web Ticketing IT Helpdesk Internal</p>
                    <p>Jam Layanan IT: Senin – Jumat (08.00 – 17.00 WIB)</p>
                </div>
            </footer>
        </div>
    );
}
