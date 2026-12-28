import { usePage } from '@inertiajs/react';
import {
    contrastTextColor,
    darkenHex,
    hexToRgba,
    resolvePriorityColor,
} from '@/lib/colors';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types/ui';

type Props = {
    name?: string | null;
    level?: number | null;
    colorHex?: string | null;
    colorToken?: string | null;
    className?: string;
};

export default function PriorityBadge({
    name,
    level,
    colorHex,
    colorToken,
    className,
}: Props) {
    const { appearance } = usePage<SharedProps>().props;

    if (!name) {
        return (
            <span className={cn('text-muted-foreground text-xs italic', className)}>
                Belum diset
            </span>
        );
    }

    const sharedHex = appearance?.colors?.priority?.[name];
    const color = resolvePriorityColor(name, colorHex ?? sharedHex, colorToken);
    const isCritical =
        name.toLowerCase() === 'critical' || level === 4 || colorToken === 'red';

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded px-2 py-0.5 text-xs tracking-wide',
                isCritical ? 'font-bold' : 'border font-medium',
                className,
            )}
            style={
                isCritical
                    ? {
                          backgroundColor: color,
                          borderColor: color,
                          color: contrastTextColor(color),
                      }
                    : {
                          backgroundColor: hexToRgba(color, 0.12),
                          borderColor: hexToRgba(color, 0.4),
                          color: darkenHex(color, 0.35),
                      }
            }
        >
            {isCritical && (
                <span
                    aria-hidden
                    className="h-1.5 w-1.5 animate-pulse rounded-full bg-current"
                />
            )}
            {name}
        </span>
    );
}
