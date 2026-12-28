<?php

namespace App\Support;

use App\Models\Status;
use Illuminate\Database\Eloquent\Builder;

class StatusWorkflow
{
    /**
     * Transisi status yang diizinkan lewat pembaruan tiket biasa.
     *
     * Kunci memakai peran sistem (system_key), bukan nama, agar tetap benar
     * setelah Superadmin mengganti nama status. Status Resolved bersifat final
     * dan tidak dapat berpindah lagi.
     *
     * @return array<string, array<int, string>>
     */
    public static function transitions(): array
    {
        return [
            Status::KEY_OPEN => [Status::KEY_IN_PROGRESS, Status::KEY_WAITING, Status::KEY_RESOLVED],
            Status::KEY_IN_PROGRESS => [Status::KEY_WAITING, Status::KEY_RESOLVED],
            Status::KEY_WAITING => [Status::KEY_IN_PROGRESS, Status::KEY_RESOLVED],
            Status::KEY_RESOLVED => [],
        ];
    }

    /**
     * Status yang boleh dipilih dari status saat ini (termasuk status itu sendiri).
     *
     * Status sistem memakai aturan alur eksplisit. Status tambahan aktif dapat
     * dipilih dari status sistem mana pun, dan dari status tambahan tersebut
     * tiket dapat dipindahkan ke status aktif lain. Status penyelesaian tetap
     * final.
     *
     * @return array<int, int>
     */
    public static function allowedStatusIds(?Status $current): array
    {
        $activeIds = Status::query()
            ->where('is_active', true)
            ->orderBy('order')
            ->pluck('id')
            ->all();

        if ($current === null) {
            return $activeIds;
        }

        if ($current->isResolvedStatus()) {
            return [$current->id];
        }

        $transitions = self::transitions();

        if ($current->system_key === null || ! array_key_exists($current->system_key, $transitions)) {
            return array_values(array_unique([$current->id, ...$activeIds]));
        }

        $allowedKeys = array_values(array_unique([
            $current->system_key,
            ...$transitions[$current->system_key],
        ]));

        $ids = Status::query()
            ->where('is_active', true)
            ->where(function (Builder $query) use ($allowedKeys): void {
                $query->whereIn('system_key', $allowedKeys)->orWhereNull('system_key');
            })
            ->pluck('id')
            ->all();

        return array_values(array_unique([$current->id, ...$ids]));
    }

    /**
     * Status yang boleh diselesaikan dengan bukti foto.
     *
     * Status tambahan tetap dapat dipindahkan ke status penyelesaian lewat
     * dropdown Tindak Lanjut, tetapi dialog bukti foto hanya untuk tiga status
     * operasional ini.
     */
    public static function isResolvable(?Status $current): bool
    {
        return $current !== null
            && in_array($current->system_key, [
                Status::KEY_OPEN,
                Status::KEY_IN_PROGRESS,
                Status::KEY_WAITING,
            ], true);
    }

    /**
     * Status tujuan saat tiket dibuka kembali oleh Superadmin.
     *
     * Memakai peran sistem agar tetap benar setelah rename. Bila status
     * In Progress/Open sudah dihapus, gunakan status aktif non-penyelesaian
     * pertama; null berarti tiket tidak dapat dibuka kembali.
     */
    public static function reopenTarget(): ?Status
    {
        $target = Status::query()
            ->where('system_key', Status::KEY_IN_PROGRESS)
            ->where('is_active', true)
            ->first()
            ?? Status::query()
                ->where('system_key', Status::KEY_OPEN)
                ->where('is_active', true)
                ->first();

        if ($target !== null) {
            return $target;
        }

        return Status::query()
            ->where('is_active', true)
            ->where(function (Builder $query): void {
                $query->whereNull('system_key')
                    ->orWhere('system_key', '!=', Status::KEY_RESOLVED);
            })
            ->orderBy('order')
            ->first();
    }

    /**
     * Peta status sistem beserta nama bawaan, urutan, dan warna defaultnya.
     *
     * @return array<string, array{name: string, order: int, color_hex: string, color_token: string}>
     */
    public static function canonicalStatuses(): array
    {
        return [
            Status::KEY_OPEN => [
                'name' => Status::NAME_OPEN,
                'order' => 1,
                'color_hex' => '#2563EB',
                'color_token' => 'blue',
            ],
            Status::KEY_IN_PROGRESS => [
                'name' => Status::NAME_IN_PROGRESS,
                'order' => 2,
                'color_hex' => '#F59E0B',
                'color_token' => 'amber',
            ],
            Status::KEY_WAITING => [
                'name' => Status::NAME_WAITING,
                'order' => 3,
                'color_hex' => '#7C3AED',
                'color_token' => 'purple',
            ],
            Status::KEY_RESOLVED => [
                'name' => Status::NAME_RESOLVED,
                'order' => 4,
                'color_hex' => '#16A34A',
                'color_token' => 'green',
            ],
        ];
    }
}
