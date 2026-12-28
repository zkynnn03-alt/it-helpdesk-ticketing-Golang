<?php

namespace App\Models;

use App\Support\StatusWorkflow;
use Database\Factories\TicketFactory;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasOne;

class Ticket extends Model
{
    /** @use HasFactory<TicketFactory> */
    use HasFactory;

    protected $fillable = [
        'ticket_number',
        'reporter_name',
        'reporter_department',
        'department_id',
        'reporter_floor',
        'location',
        'title',
        'description',
        'category_id',
        'priority_id',
        'status_id',
        'pic_id',
        'locked_at',
        'lock_expires_at',
        'created_by_name',
        'created_by_type',
        'updated_by_name',
        'resolution_notes',
        'resolved_at',
        'closed_at',
    ];

    protected $casts = [
        'locked_at' => 'datetime',
        'lock_expires_at' => 'datetime',
        'resolved_at' => 'datetime',
        'closed_at' => 'datetime',
    ];

    // ── Relationships ──────────────────────────────────────────────────────────

    /** @return BelongsTo<Category, $this> */
    public function category(): BelongsTo
    {
        return $this->belongsTo(Category::class);
    }

    /** @return BelongsTo<Department, $this> */
    public function department(): BelongsTo
    {
        return $this->belongsTo(Department::class);
    }

    /** @return BelongsTo<User, $this> */
    public function pic(): BelongsTo
    {
        return $this->belongsTo(User::class, 'pic_id');
    }

    /** @return BelongsTo<Priority, $this> */
    public function priority(): BelongsTo
    {
        return $this->belongsTo(Priority::class);
    }

    /** @return BelongsTo<Status, $this> */
    public function status(): BelongsTo
    {
        return $this->belongsTo(Status::class);
    }

    /** @return HasMany<TicketHistory, $this> */
    public function histories(): HasMany
    {
        return $this->hasMany(TicketHistory::class)->orderBy('created_at', 'asc');
    }

    /** @return HasMany<TicketAttachment, $this> */
    public function attachments(): HasMany
    {
        return $this->hasMany(TicketAttachment::class);
    }

    /** @return HasOne<TicketAttachment, $this> */
    public function resolutionProof(): HasOne
    {
        return $this->hasOne(TicketAttachment::class)
            ->where('purpose', TicketAttachment::PURPOSE_RESOLUTION_PROOF)
            ->latestOfMany();
    }

    // ── Scopes ─────────────────────────────────────────────────────────────────

    /**
     * Filter tiket berdasarkan parameter pencarian dari request admin.
     *
     * @param  Builder<Ticket>  $query
     * @param  array<string, mixed>  $filters
     * @return Builder<Ticket>
     */
    public function scopeFilter(Builder $query, array $filters): Builder
    {
        $query->when($filters['keyword'] ?? null, function (Builder $q, string $keyword) {
            $q->where(function (Builder $inner) use ($keyword) {
                $inner->where('ticket_number', 'like', "%{$keyword}%")
                    ->orWhere('title', 'like', "%{$keyword}%")
                    ->orWhere('reporter_name', 'like', "%{$keyword}%");
            });
        });

        $query->when($filters['status_id'] ?? null, fn (Builder $q, int $id) => $q->where('status_id', $id));
        $query->when($filters['priority_id'] ?? null, fn (Builder $q, int $id) => $q->where('priority_id', $id));
        $query->when($filters['category_id'] ?? null, fn (Builder $q, int $id) => $q->where('category_id', $id));
        $query->when($filters['department_id'] ?? null, fn (Builder $q, int $id) => $q->where('department_id', $id));
        $query->when($filters['pic_id'] ?? null, fn (Builder $q, int $id) => $q->where('pic_id', $id));
        $query->when($filters['reporter_name'] ?? null, fn (Builder $q, string $name) => $q->where('reporter_name', 'like', "%{$name}%"));
        $query->when($filters['department'] ?? null, fn (Builder $q, string $dept) => $q->where('reporter_department', 'like', "%{$dept}%"));

        $query->when($filters['date_from'] ?? null, fn (Builder $q, string $date) => $q->whereDate('created_at', '>=', $date));
        $query->when($filters['date_to'] ?? null, fn (Builder $q, string $date) => $q->whereDate('created_at', '<=', $date));

        return $query;
    }

    // ── Helpers ────────────────────────────────────────────────────────────────

    /**
     * Mengecek apakah tiket sudah dalam status terminal.
     *
     * Peran sistem dipakai agar rename status tidak merusak alur. Closed
     * dipertahankan sebagai toleransi data lama.
     */
    public function isResolved(): bool
    {
        return $this->status?->isResolvedStatus() ?? false;
    }

    /**
     * Apakah tiket masih boleh diselesaikan dengan bukti foto.
     */
    public function canBeResolved(): bool
    {
        return ! $this->isResolved()
            && StatusWorkflow::isResolvable($this->status)
            && Status::resolveTarget() !== null;
    }

    /**
     * Mengecek apakah tiket sudah ditutup (data lama).
     */
    public function isClosed(): bool
    {
        return $this->status?->name === Status::NAME_CLOSED;
    }
}
