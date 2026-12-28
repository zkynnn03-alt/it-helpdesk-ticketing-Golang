/**
 * Sumber warna fallback untuk seluruh UI.
 *
 * Sumber utama tetap color_hex dari database dan dibagikan lewat shared prop
 * `appearance.colors`. Nilai di sini hanya dipakai bila prop belum tersedia
 * (mis. saat pertama render) atau data lama tidak memiliki color_hex.
 */
export const DEFAULT_STATUS_COLORS: Record<string, string> = {
    Open: '#2563EB',
    'In Progress': '#F59E0B',
    Waiting: '#7C3AED',
    Resolved: '#16A34A',
};

export const DEFAULT_PRIORITY_COLORS: Record<string, string> = {
    Low: '#16A34A',
    Medium: '#EAB308',
    High: '#EA580C',
    Critical: '#DC2626',
};

const LEGACY_TOKEN_COLORS: Record<string, string> = {
    blue: '#2563EB',
    navy: '#1D4ED8',
    blue_dark: '#1D4ED8',
    yellow: '#EAB308',
    amber: '#F59E0B',
    orange: '#EA580C',
    green: '#16A34A',
    purple: '#7C3AED',
    red: '#DC2626',
    neutral: '#64748B',
    gray: '#64748B',
};

export function resolveStatusColor(
    name?: string | null,
    hex?: string | null,
    colorToken?: string | null,
): string {
    if (hex) {
        return hex;
    }

    if (name && DEFAULT_STATUS_COLORS[name]) {
        return DEFAULT_STATUS_COLORS[name];
    }

    if (colorToken && LEGACY_TOKEN_COLORS[colorToken]) {
        return LEGACY_TOKEN_COLORS[colorToken];
    }

    return '#64748B';
}

export function resolvePriorityColor(
    name?: string | null,
    hex?: string | null,
    colorToken?: string | null,
): string {
    if (hex) {
        return hex;
    }

    if (name && DEFAULT_PRIORITY_COLORS[name]) {
        return DEFAULT_PRIORITY_COLORS[name];
    }

    if (colorToken && LEGACY_TOKEN_COLORS[colorToken]) {
        return LEGACY_TOKEN_COLORS[colorToken];
    }

    return '#64748B';
}

/** Ubah HEX menjadi rgba() dengan opasitas tertentu. */
export function hexToRgba(hex: string, alpha: number): string {
    const normalized = hex.replace('#', '');

    if (!/^[0-9a-fA-F]{6}$/.test(normalized)) {
        return `rgba(100, 116, 139, ${alpha})`;
    }

    const r = parseInt(normalized.slice(0, 2), 16);
    const g = parseInt(normalized.slice(2, 4), 16);
    const b = parseInt(normalized.slice(4, 6), 16);

    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

/** Campur HEX dengan hitam agar teks tetap terbaca di latar tint. */
export function darkenHex(hex: string, amount = 0.35): string {
    const normalized = hex.replace('#', '');

    if (!/^[0-9a-fA-F]{6}$/.test(normalized)) {
        return '#334155';
    }

    const channels = [0, 2, 4].map((index) =>
        Math.round(
            parseInt(normalized.slice(index, index + 2), 16) * (1 - amount),
        ),
    );

    return `#${channels
        .map((channel) => channel.toString(16).padStart(2, '0'))
        .join('')}`;
}

/** Pilih teks putih atau gelap berdasarkan luminansi warna latar. */
export function contrastTextColor(hex: string): string {
    const normalized = hex.replace('#', '');

    if (!/^[0-9a-fA-F]{6}$/.test(normalized)) {
        return '#FFFFFF';
    }

    const [r, g, b] = [0, 2, 4].map((index) =>
        parseInt(normalized.slice(index, index + 2), 16),
    );
    const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255;

    return luminance > 0.6 ? '#1F2937' : '#FFFFFF';
}
