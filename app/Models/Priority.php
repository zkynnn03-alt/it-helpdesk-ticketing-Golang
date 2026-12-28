<?php

namespace App\Models;

use Database\Factories\PriorityFactory;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Priority extends Model
{
    /** @use HasFactory<PriorityFactory> */
    use HasFactory;

    protected $fillable = [
        'name',
        'level',
        'color_token',
        'color_hex',
        'is_active',
    ];

    protected $casts = [
        'level' => 'integer',
        'is_active' => 'boolean',
    ];

    /** Level constants untuk kemudahan referensi. */
    const LEVEL_LOW = 1;

    const LEVEL_MEDIUM = 2;

    const LEVEL_HIGH = 3;

    const LEVEL_CRITICAL = 4;

    /**
     * Warna default prioritas.
     *
     * @var array<string, string>
     */
    const DEFAULT_COLORS = [
        'Low' => '#16A34A',
        'Medium' => '#EAB308',
        'High' => '#EA580C',
        'Critical' => '#DC2626',
    ];

    /**
     * Warna final prioritas: color_hex dari pengaturan tampilan, atau default
     * berdasarkan nama/level prioritas bila belum diatur.
     */
    public function colorHex(): string
    {
        if (filled($this->color_hex)) {
            return $this->color_hex;
        }

        return self::DEFAULT_COLORS[$this->name] ?? match ($this->level) {
            self::LEVEL_LOW => self::DEFAULT_COLORS['Low'],
            self::LEVEL_MEDIUM => self::DEFAULT_COLORS['Medium'],
            self::LEVEL_HIGH => self::DEFAULT_COLORS['High'],
            self::LEVEL_CRITICAL => self::DEFAULT_COLORS['Critical'],
            default => '#64748B',
        };
    }

    /** @return HasMany<Ticket, $this> */
    public function tickets(): HasMany
    {
        return $this->hasMany(Ticket::class);
    }

    /** @param Builder<Priority> $query
     * @return Builder<Priority>
     */
    public function scopeActive(Builder $query): Builder
    {
        return $query->where('is_active', true)->orderBy('level');
    }
}
