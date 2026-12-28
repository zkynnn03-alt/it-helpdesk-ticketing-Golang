import { ChevronDown, Filter, RotateCcw, Search } from 'lucide-react';
import type { ChangeEvent, FormEvent, ReactElement, ReactNode } from 'react';
import { Children, isValidElement, useId } from 'react';
import { cn } from '@/lib/utils';

/**
 * Standar tunggal kontrol filter: tinggi 44px, lebar 100% kolom grid,
 * box-sizing border-box, radius/border/font/padding identik.
 * Dipakai untuk input teks, select, dan input tanggal di seluruh FilterBar.
 */
export const FILTER_CONTROL_CLASS =
    'box-border h-11 w-full min-w-0 rounded-lg border border-[#D9E0E8] bg-white px-3 text-sm leading-none text-[#172B4D] placeholder:text-[#8A97A8] transition-colors focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none';

/**
 * Grid filter dengan kolom berukuran sama:
 * - HP: 1 kolom
 * - Tablet kecil: 2 kolom
 * - Tablet lebar: 3 kolom
 * - Desktop lebar (>= 1280px): 5 kolom
 *
 * Tailwind `grid-cols-N` menghasilkan `repeat(N, minmax(0, 1fr))`, sehingga
 * semua field pada satu breakpoint selalu memiliki lebar yang sama persis.
 */
const DEFAULT_GRID_CLASS =
    'grid grid-cols-1 gap-x-3 gap-y-4 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5';

type FilterBarProps = {
    children: ReactNode;
    /** Handler submit form — dipasangkan dengan handleSearch halaman masing-masing. */
    onSubmit: (e: FormEvent) => void;
    /** Handler reset filter; button Reset hanya tampil bila tersedia DAN ada filter aktif. */
    onReset?: () => void;
    /** Jumlah filter aktif saat ini (bersumber dari prop filters server). */
    activeCount: number;
    /** Judul kecil di atas baris filter. */
    title?: string;
    /** Teks tombol kirim. */
    submitLabel?: string;
    /** Ganti jumlah kolom untuk halaman dengan field lebih sedikit. */
    gridClass?: string;
    /** Konten tambahan di kiri area tombol (mis. filter khusus halaman). */
    footerLeft?: ReactNode;
};

/**
 * Kartu filter seragam untuk halaman daftar admin.
 * Logika filter tetap milik halaman (state + router.get), komponen ini
 * hanya menyeragamkan tampilan: judul, badge jumlah filter aktif,
 * grid kolom sama lebar, serta tombol Reset + Terapkan Filter
 * yang selalu berada di footer terpisah di bawah seluruh field.
 */
export function FilterBar({
    children,
    onSubmit,
    onReset,
    activeCount,
    title = 'Filter & Pencarian',
    submitLabel = 'Terapkan Filter',
    gridClass = DEFAULT_GRID_CLASS,
    footerLeft,
}: FilterBarProps) {
    const canReset = Boolean(onReset) && activeCount > 0;

    return (
        <div className="mb-6 rounded-xl border border-[#D9E0E8] bg-white p-4 shadow-2xs sm:p-5">
            <form onSubmit={onSubmit}>
                <div className="flex flex-wrap items-center gap-2">
                    <Filter className="h-3.5 w-3.5 shrink-0 text-[#174A8B]" />
                    <p className="text-xs font-bold tracking-wider text-[#172B4D] uppercase">
                        {title}
                    </p>
                    {activeCount > 0 && (
                        <span className="rounded-full bg-[#E8F1FC] px-2 py-0.5 text-[10px] font-bold text-[#174A8B]">
                            {activeCount} filter aktif
                        </span>
                    )}
                </div>

                <div className={cn('mt-4', gridClass)}>{children}</div>

                <div className="mt-4 flex flex-col gap-3 border-t border-[#D9E0E8] pt-4 sm:flex-row sm:items-center sm:justify-between">
                    {footerLeft ? (
                        <div className="min-w-0">{footerLeft}</div>
                    ) : (
                        <span className="hidden sm:block" />
                    )}
                    <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                        {canReset && (
                            <button
                                type="button"
                                onClick={onReset}
                                className="inline-flex h-11 w-full items-center justify-center gap-1.5 rounded-lg px-4 text-xs font-medium text-[#526174] transition-colors hover:bg-red-50 hover:text-[#B42318] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none sm:w-auto"
                            >
                                <RotateCcw className="h-3.5 w-3.5" />
                                <span>Reset Filter</span>
                            </button>
                        )}
                        <button
                            type="submit"
                            className="inline-flex h-11 w-full items-center justify-center gap-1.5 rounded-lg bg-[#174A8B] px-5 text-xs font-semibold text-white shadow-2xs transition-colors hover:bg-[#123B70] focus:ring-2 focus:ring-[#174A8B]/40 focus:ring-offset-2 focus:outline-none sm:w-auto"
                        >
                            <Filter className="h-3.5 w-3.5" />
                            <span>{submitLabel}</span>
                        </button>
                    </div>
                </div>
            </form>
        </div>
    );
}

type FilterFieldProps = {
    children: ReactNode;
    label: string;
    htmlFor?: string;
    className?: string;
};

/** Satu sel filter: label di atas + kontrol yang mengisi lebar kolom. */
export function FilterField({
    children,
    label,
    htmlFor,
    className,
}: FilterFieldProps) {
    return (
        <div className={cn('min-w-0 w-full', className)}>
            <label
                htmlFor={htmlFor}
                className="mb-1.5 block text-xs leading-4 font-semibold text-[#172B4D]"
            >
                {label}
            </label>
            {children}
        </div>
    );
}

type FilterSearchFieldProps = {
    /** Label di atas input. */
    label: string;
    id?: string;
    value: string;
    onChange: (value: string) => void;
    placeholder?: string;
};

/** Input pencarian dengan ikon kaca pembesar di kiri. */
export function FilterSearchField({
    label,
    id,
    value,
    onChange,
    placeholder,
}: FilterSearchFieldProps) {
    return (
        <FilterField label={label} htmlFor={id}>
            <div className="relative min-w-0 w-full">
                <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-[#526174]" />
                <input
                    id={id}
                    type="text"
                    value={value}
                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                        onChange(e.target.value)
                    }
                    placeholder={placeholder}
                    className={cn(FILTER_CONTROL_CLASS, 'pr-3 pl-9')}
                />
            </div>
        </FilterField>
    );
}

type FilterSelectProps = {
    id?: string;
    value: string;
    onChange: (e: ChangeEvent<HTMLSelectElement>) => void;
    children: ReactNode;
    className?: string;
    /** Tooltip kustom; default memakai label opsi yang sedang dipilih. */
    title?: string;
};

/**
 * Label opsi terpilih, dipakai sebagai tooltip agar nilai panjang tetap
 * dapat dibaca utuh walau teks di dalam select terpotong (truncate).
 */
function selectedOptionLabel(children: ReactNode, value: string): string | undefined {
    for (const child of Children.toArray(children)) {
        if (!isValidElement(child)) {
            continue;
        }

        const option = child as ReactElement<{
            value?: string | number;
            children?: ReactNode;
        }>;

        if (String(option.props.value ?? '') !== String(value)) {
            continue;
        }

        const label = option.props.children;

        return typeof label === 'string' || typeof label === 'number'
            ? String(label)
            : undefined;
    }

    return undefined;
}

/** Select native dengan tampilan dan ukuran seragam di semua browser. */
export function FilterSelect({
    id,
    value,
    onChange,
    children,
    className,
    title,
}: FilterSelectProps) {
    return (
        <div className="relative min-w-0 w-full">
            <select
                id={id}
                value={value}
                onChange={onChange}
                title={title ?? selectedOptionLabel(children, value)}
                className={cn(
                    FILTER_CONTROL_CLASS,
                    'appearance-none truncate pr-9',
                    className,
                )}
            >
                {children}
            </select>
            <ChevronDown
                aria-hidden
                className="pointer-events-none absolute top-1/2 right-3 h-4 w-4 -translate-y-1/2 text-[#526174]"
            />
        </div>
    );
}

type FilterDateRangeProps = {
    /** Label grup untuk pembaca layar. */
    label?: string;
    fromValue: string;
    toValue: string;
    onFromChange: (value: string) => void;
    onToChange: (value: string) => void;
    fromLabel?: string;
    toLabel?: string;
    fromId?: string;
    toId?: string;
};

/**
 * Pasangan input tanggal yang menempati tepat dua kolom grid.
 *
 * Setiap input tanggal berukuran sama dengan field lain: kolom pemisah
 * "s/d" selebar gap grid (0.75rem) dihitung sebagai pengganti gap, sehingga
 * lebar tiap input = lebar satu kolom grid. Di layar sempit, kedua tanggal
 * ditumpuk dengan pemisah "s/d" di antaranya.
 */
export function FilterDateRange({
    label = 'Periode Tanggal',
    fromValue,
    toValue,
    onFromChange,
    onToChange,
    fromLabel = 'Tanggal Mulai',
    toLabel = 'Tanggal Akhir',
    fromId,
    toId,
}: FilterDateRangeProps) {
    const autoId = useId();
    const fromInputId = fromId ?? `filter-date-from-${autoId}`;
    const toInputId = toId ?? `filter-date-to-${autoId}`;

    return (
        <div
            role="group"
            aria-label={label}
            className="min-w-0 w-full sm:col-span-2"
        >
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-[minmax(0,1fr)_0.75rem_minmax(0,1fr)] sm:items-end sm:gap-0">
                <div className="min-w-0">
                    <label
                        htmlFor={fromInputId}
                        className="mb-1.5 block text-xs leading-4 font-semibold text-[#172B4D]"
                    >
                        {fromLabel}
                    </label>
                    <input
                        id={fromInputId}
                        type="date"
                        value={fromValue}
                        onChange={(e) => onFromChange(e.target.value)}
                        className={FILTER_CONTROL_CLASS}
                    />
                </div>

                <span
                    aria-hidden
                    className="flex h-4 items-center justify-center text-[10px] leading-none font-semibold text-[#526174] sm:h-11"
                >
                    s/d
                </span>

                <div className="min-w-0">
                    <label
                        htmlFor={toInputId}
                        className="mb-1.5 block text-xs leading-4 font-semibold text-[#172B4D]"
                    >
                        {toLabel}
                    </label>
                    <input
                        id={toInputId}
                        type="date"
                        value={toValue}
                        onChange={(e) => onToChange(e.target.value)}
                        className={FILTER_CONTROL_CLASS}
                    />
                </div>
            </div>
        </div>
    );
}
