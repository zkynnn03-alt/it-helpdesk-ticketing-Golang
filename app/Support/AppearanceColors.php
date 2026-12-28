<?php

namespace App\Support;

use App\Services\GoHelpdeskApi;
use Illuminate\Support\Facades\Cache;

class AppearanceColors
{
    const CACHE_KEY = 'appearance.colors';

    /**
     * Sumber warna tunggal untuk seluruh UI.
     *
     * @return array{status: array<string, string>, priority: array<string, string>, status_by_id: array<int, string>, priority_by_id: array<int, string>}
     */
    public static function all(): array
    {
        return Cache::rememberForever(
            self::CACHE_KEY,
            static fn (): array => app(GoHelpdeskApi::class)->appearanceColors(),
        );
    }

    /**
     * Hapus cache agar perubahan warna langsung terlihat.
     */
    public static function forget(): void
    {
        Cache::forget(self::CACHE_KEY);
    }

    /**
     * Warna default untuk reset pengaturan tampilan.
     *
     * @return array{status: array<string, string>, priority: array<string, string>}
     */
    public static function defaults(): array
    {
        return [
            'status' => [
                'Open' => '#2563EB',
                'In Progress' => '#F59E0B',
                'Waiting' => '#7C3AED',
                'Resolved' => '#16A34A',
            ],
            'priority' => [
                'Low' => '#16A34A',
                'Medium' => '#EAB308',
                'High' => '#EA580C',
                'Critical' => '#DC2626',
            ],
        ];
    }
}
