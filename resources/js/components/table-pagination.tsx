import { Link } from '@inertiajs/react';

export type PaginationLink = {
    url?: string | null;
    label: string;
    active: boolean;
};

type TablePaginationProps = {
    links: PaginationLink[];
    /** Label navigasi untuk pembaca layar. */
    ariaLabel?: string;
};

/**
 * Navigasi halaman tabel admin.
 * Tampil hanya bila data lebih dari satu halaman (`links` > 3), sama seperti
 * perilaku pagination sebelumnya. Label bawaan Laravel (`&laquo; Previous`)
 * tetap dirender sebagai HTML agar panahnya tidak tampil sebagai entitas.
 */
export function TablePagination({
    links,
    ariaLabel = 'Navigasi halaman',
}: TablePaginationProps) {
    if (!links || links.length <= 3) {
        return null;
    }

    return (
        <nav
            aria-label={ariaLabel}
            className="flex flex-wrap items-center justify-center gap-1 border-t border-[#D9E0E8] p-4 text-xs"
        >
            {links.map((link, idx) => {
                if (!link.url) {
                    return (
                        <span
                            key={idx}
                            aria-disabled="true"
                            className="rounded px-3 py-1.5 text-gray-400 select-none"
                            dangerouslySetInnerHTML={{ __html: link.label }}
                        />
                    );
                }

                return (
                    <Link
                        key={idx}
                        href={link.url}
                        preserveState
                        aria-current={link.active ? 'page' : undefined}
                        className={`rounded px-3 py-1.5 transition-colors ${
                            link.active
                                ? 'bg-[#174A8B] font-semibold text-white'
                                : 'text-[#172B4D] hover:bg-gray-100'
                        }`}
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                );
            })}
        </nav>
    );
}
