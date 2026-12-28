import { Info } from 'lucide-react';
import { useState } from 'react';
import type { PointerEvent as ReactPointerEvent, ReactNode } from 'react';
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from '@/components/ui/tooltip';
import { cn } from '@/lib/utils';

type InfoTooltipProps = {
    /** Isi keterangan (teks pendek atau JSX kecil). */
    content: ReactNode;
    /** Teks untuk label aksesibilitas ikon, mis. "Keterangan Kategori Printer". */
    ariaLabel: string;
    /** Arah muncul tooltip; default di atas. */
    side?: 'top' | 'right' | 'bottom' | 'left';
    /** Kelas tambahan untuk ikon. */
    className?: string;
    /** Kelas tambahan untuk konten tooltip. */
    contentClassName?: string;
};

/**
 * Ikon info kecil yang membuka keterangan.
 * Perangkat berkursor: terbuka saat hover / fokus keyboard (mekanisme bawaan Radix).
 * Perangkat sentuh: dikontrol — ketuk ikon untuk buka, ketuk lagi/di luar untuk tutup.
 * Tidak memotong informasi wajib — hanya melengkapi keterangan tambahan.
 */
export function InfoTooltip({
    content,
    ariaLabel,
    side = 'top',
    className,
    contentClassName,
}: InfoTooltipProps) {
    const [open, setOpen] = useState(false);
    // Perangkat tanpa kursor (layar sentuh) membuka/menutup dengan ketukan;
    // perangkat berkursor diserahkan sepenuhnya pada hover/fokus Radix agar
    // tidak terjadi konflik antara hover dan toggle klik.
    const canHover =
        typeof window !== 'undefined' &&
        window.matchMedia('(hover: hover) and (pointer: fine)').matches;

    return (
        <Tooltip
            open={canHover ? undefined : open}
            onOpenChange={setOpen}
            disableHoverableContent={!canHover}
        >
            <TooltipTrigger
                asChild
                {...(canHover
                    ? {}
                    : {
                          // preventDefault memblokir internal Radix yang menutup
                          // tooltip pada pointerdown, sehingga ketukan kedua
                          // benar-benar menutup (toggle milik kita).
                          onPointerDown: (e: ReactPointerEvent) => {
                              e.preventDefault();
                              e.stopPropagation();
                              setOpen((v) => !v);
                          },
                      })}
            >
                <button
                    type="button"
                    aria-label={ariaLabel}
                    className={cn(
                        'inline-flex cursor-pointer items-center align-middle text-[#94A3B8] transition-colors hover:text-[#174A8B] focus:text-[#174A8B] focus:outline-none',
                        className,
                    )}
                >
                    <Info className="h-3.5 w-3.5" aria-hidden />
                </button>
            </TooltipTrigger>
            <TooltipContent
                side={side}
                collisionPadding={12}
                className={cn(
                    'max-w-xs text-[11px] leading-relaxed',
                    contentClassName,
                )}
                onPointerDownOutside={
                    canHover
                        ? undefined
                        : (e) => {
                              // Ketukan di luar ikon menutup tooltip pada layar sentuh.
                              e.preventDefault();
                              setOpen(false);
                          }
                }
            >
                {content}
            </TooltipContent>
        </Tooltip>
    );
}
