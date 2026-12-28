import { InfoTooltip } from '@/components/info-tooltip';
import { cn } from '@/lib/utils';

type Props = {
    id: string;
    label: string;
    value: string;
    onChange: (value: string) => void;
    hint?: string;
    error?: string;
    disabled?: boolean;
};

/**
 * Pemilih warna HEX untuk CRUD status & prioritas.
 * Input color native dipasangkan dengan input teks agar kode HEX dapat
 * diketik langsung maupun dipilih dari palet.
 */
export default function ColorField({
    id,
    label,
    value,
    onChange,
    hint,
    error,
    disabled = false,
}: Props) {
    const safeValue = /^#[0-9A-Fa-f]{6}$/.test(value) ? value : '#64748B';

    return (
        <div className="space-y-1">
            <label
                htmlFor={id}
                className="flex items-center gap-1 text-xs font-semibold text-[#172B4D]"
            >
                <span>
                    {label}{' '}
                    <span className="font-normal text-[#526174]">
                        (HEX)
                    </span>
                </span>
                {hint && (
                    <InfoTooltip
                        content={hint}
                        ariaLabel={`Keterangan ${label.toLowerCase()}`}
                    />
                )}
            </label>

            <div className="flex items-center gap-2">
                <input
                    id={`${id}-picker`}
                    type="color"
                    value={safeValue}
                    disabled={disabled}
                    onChange={(e) => onChange(e.target.value.toUpperCase())}
                    aria-label={`Pilih ${label.toLowerCase()}`}
                    className="h-9 w-11 shrink-0 cursor-pointer rounded-lg border border-[#D9E0E8] bg-white p-1 disabled:cursor-not-allowed disabled:opacity-50"
                />
                <input
                    id={id}
                    type="text"
                    required
                    maxLength={7}
                    value={value}
                    disabled={disabled}
                    onChange={(e) => onChange(e.target.value)}
                    placeholder="#2563EB"
                    spellCheck={false}
                    className={cn(
                        'h-9 w-full min-w-0 rounded-lg border px-3 font-mono text-xs uppercase focus:border-[#174A8B] focus:outline-none disabled:bg-gray-50 disabled:text-gray-400',
                        error ? 'border-[#B42318]' : 'border-[#D9E0E8]',
                    )}
                />
            </div>

            {error && <p className="text-xs text-[#B42318]">{error}</p>}
        </div>
    );
}
