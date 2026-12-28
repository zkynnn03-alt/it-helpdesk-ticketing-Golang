<?php

namespace App\Models;

use Database\Factories\StatusFactory;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Status extends Model
{
    /** @use HasFactory<StatusFactory> */
    use HasFactory;

    protected $fillable = [
        'name',
        'system_key',
        'order',
        'color_token',
        'color_hex',
        'is_active',
    ];

    protected $casts = [
        'order' => 'integer',
        'is_active' => 'boolean',
    ];

    /** Nama status untuk kemudahan referensi tanpa hardcode string. */
    const NAME_OPEN = 'Open';

    const NAME_ASSIGNED = 'Assigned';

    const NAME_IN_PROGRESS = 'In Progress';

    const NAME_WAITING = 'Waiting';

    const NAME_RESOLVED = 'Resolved';

    const NAME_CLOSED = 'Closed';

    /**
     * Peran sistem yang stabil meski nama status diubah Superadmin.
     * Status tambahan tidak memiliki system_key.
     */
    const KEY_OPEN = 'open';

    const KEY_IN_PROGRESS = 'in_progress';

    const KEY_WAITING = 'waiting';

    const KEY_RESOLVED = 'resolved';

    /**
     * Warna default empat status operasional.
     *
     * @var array<string, string>
     */
    const DEFAULT_COLORS = [
        self::NAME_OPEN => '#2563EB',
        self::NAME_IN_PROGRESS => '#F59E0B',
        self::NAME_WAITING => '#7C3AED',
        self::NAME_RESOLVED => '#16A34A',
    ];

    /**
     * Warna default berdasarkan peran sistem, dipakai saat nama sudah diubah
     * tetapi color_hex belum diatur.
     *
     * @var array<string, string>
     */
    const DEFAULT_COLORS_BY_KEY = [
        self::KEY_OPEN => '#2563EB',
        self::KEY_IN_PROGRESS => '#F59E0B',
        self::KEY_WAITING => '#7C3AED',
        self::KEY_RESOLVED => '#16A34A',
    ];

    /**
     * Warna final status: color_hex dari pengaturan tampilan, atau default
     * berdasarkan peran sistem/nama status bila belum diatur.
     */
    public function colorHex(): string
    {
        if (filled($this->color_hex)) {
            return $this->color_hex;
        }

        return self::DEFAULT_COLORS[$this->name]
            ?? self::DEFAULT_COLORS_BY_KEY[$this->system_key ?? '']
            ?? '#64748B';
    }

    /**
     * Apakah status ini berperan sebagai status penyelesaian.
     *
     * Nama Resolved/Closed tetap dikenali sebagai toleransi data lama yang
     * belum memiliki system_key.
     */
    public function isResolvedStatus(): bool
    {
        if ($this->system_key !== null) {
            return $this->system_key === self::KEY_RESOLVED;
        }

        return in_array($this->name, [self::NAME_RESOLVED, self::NAME_CLOSED], true);
    }

    /**
     * Status yang dipakai untuk tiket baru. Bila status Open sudah dihapus
     * atau dinonaktifkan, gunakan status aktif pertama yang tersedia.
     */
    public static function defaultForNewTicket(): ?self
    {
        return self::query()
            ->where('system_key', self::KEY_OPEN)
            ->where('is_active', true)
            ->first()
            ?? self::query()
                ->where('is_active', true)
                ->where(function (Builder $query): void {
                    $query->whereNull('system_key')
                        ->orWhere('system_key', '!=', self::KEY_RESOLVED);
                })
                ->orderBy('order')
                ->first()
            ?? self::query()
                ->where('is_active', true)
                ->orderBy('order')
                ->first()
            ?? self::query()
                ->where('system_key', self::KEY_OPEN)
                ->first()
            ?? self::query()
                ->orderBy('order')
                ->first();
    }

    /**
     * Status tujuan penyelesaian tiket. Null bila status Resolved sudah
     * dihapus atau dinonaktifkan, sehingga penyelesaian harus dicegah.
     */
    public static function resolveTarget(): ?self
    {
        return self::query()
            ->where('system_key', self::KEY_RESOLVED)
            ->where('is_active', true)
            ->first()
            ?? self::query()
                ->whereNull('system_key')
                ->where('name', self::NAME_RESOLVED)
                ->where('is_active', true)
                ->first();
    }

    /** @return HasMany<Ticket, $this> */
    public function tickets(): HasMany
    {
        return $this->hasMany(Ticket::class);
    }

    /** @param Builder<Status> $query
     * @return Builder<Status>
     */
    public function scopeActive(Builder $query): Builder
    {
        return $query->where('is_active', true)->orderBy('order');
    }
}
