import { Head, Link } from '@inertiajs/react';
import { ShieldAlert } from 'lucide-react';

type Props = {
    message: string;
    nextUrl: string;
    nextLabel: string;
};

export default function Forbidden({ message, nextUrl, nextLabel }: Props) {
    return (
        <>
            <Head title="Akses Ditolak" />
            <main className="flex min-h-screen items-center justify-center bg-[#F4F6F9] px-4 py-8 text-[#172B4D]">
                <section
                    role="alert"
                    aria-labelledby="forbidden-title"
                    className="w-full max-w-lg rounded-xl border border-red-200 bg-white p-6 text-center shadow-sm sm:p-8"
                >
                    <ShieldAlert className="mx-auto mb-4 h-12 w-12 text-[#B42318]" aria-hidden="true" />
                    <h1 id="forbidden-title" className="text-xl font-bold">
                        Akses tidak diizinkan
                    </h1>
                    <p className="mt-2 text-sm text-[#526174]">{message}</p>
                    <p className="mt-2 text-sm text-[#526174]">
                        Hubungi administrator jika Anda merasa seharusnya memiliki akses.
                    </p>
                    <Link
                        href={nextUrl}
                        className="mt-6 inline-flex min-h-11 items-center justify-center rounded-lg bg-[#174A8B] px-5 py-2 text-sm font-semibold text-white transition-colors hover:bg-[#123B70] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#174A8B]"
                    >
                        {nextLabel}
                    </Link>
                </section>
            </main>
        </>
    );
}
