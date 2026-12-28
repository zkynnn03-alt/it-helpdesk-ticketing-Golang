import { usePage } from '@inertiajs/react';
import { Badge } from '@/components/ui/badge';
import {
    darkenHex,
    hexToRgba,
    resolveStatusColor,
} from '@/lib/colors';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types/ui';

type Props = {
    name?: string | null;
    colorHex?: string | null;
    colorToken?: string | null;
    className?: string;
};

export default function StatusBadge({
    name,
    colorHex,
    colorToken,
    className,
}: Props) {
    const { appearance } = usePage<SharedProps>().props;

    if (!name) {
        return (
            <Badge variant="outline" className={cn('text-xs', className)}>
                -
            </Badge>
        );
    }

    const sharedHex = appearance?.colors?.status?.[name];
    const color = resolveStatusColor(name, colorHex ?? sharedHex, colorToken);

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-semibold tracking-wide',
                className,
            )}
            style={{
                backgroundColor: hexToRgba(color, 0.12),
                borderColor: hexToRgba(color, 0.4),
                color: darkenHex(color, 0.35),
            }}
        >
            <span
                aria-hidden
                className="h-1.5 w-1.5 rounded-full bg-current opacity-70"
            />
            {name}
        </span>
    );
}
