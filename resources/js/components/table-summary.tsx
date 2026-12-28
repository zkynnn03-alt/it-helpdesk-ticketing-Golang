type TableSummaryProps = {
    /** Nomor data pertama pada halaman ini. */
    from?: number | null;
    /** Nomor data terakhir pada halaman ini. */
    to?: number | null;
    /** Jumlah seluruh data setelah filter. */
    total: number;
    /** Sebutan data, mis. "tiket", "pengguna", "log aktivitas". */
    itemLabel: string;
    /** Keterangan tambahan di sisi kanan (opsional). */
    hint?: string;
};

/**
 * Baris ringkasan jumlah data di atas tabel admin.
 * Dipakai bersama agar teks dan spasinya konsisten di semua halaman.
 */
export function TableSummary({
    from,
    to,
    total,
    itemLabel,
    hint,
}: TableSummaryProps) {
    return (
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#D9E0E8] p-4 text-xs text-[#526174]">
            <span>
                Menampilkan{' '}
                <strong>
                    {from || 0} - {to || 0}
                </strong>{' '}
                dari <strong>{total}</strong> total {itemLabel}
            </span>
            {hint && <span className="text-[11px] text-[#526174]">{hint}</span>}
        </div>
    );
}
