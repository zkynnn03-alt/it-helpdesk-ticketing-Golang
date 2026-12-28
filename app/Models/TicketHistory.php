<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class TicketHistory extends Model
{
    /**
     * Tabel ini append-only — hanya punya created_at, tidak punya updated_at.
     */
    public $timestamps = false;

    protected $fillable = [
        'ticket_id',
        'actor_name',
        'actor_type',
        'action',
        'field_changed',
        'old_value',
        'new_value',
        'proof_attachment_id',
        'resolution_notes',
        'created_at',
    ];

    protected $casts = [
        'created_at' => 'datetime',
    ];

    /** Konstanta jenis aksi untuk konsistensi pencatatan. */
    const ACTION_TICKET_CREATED = 'ticket_created';

    const ACTION_STATUS_CHANGED = 'status_changed';

    const ACTION_PIC_ASSIGNED = 'pic_assigned';

    const ACTION_PRIORITY_CHANGED = 'priority_changed';

    const ACTION_NOTE_ADDED = 'note_added';

    const ACTION_LOCK_OVERRIDE = 'lock_override';

    const ACTION_TICKET_RESOLVED = 'ticket_resolved';

    const ACTION_TICKET_CLOSED = 'ticket_closed';

    const ACTION_TICKET_REOPENED = 'ticket_reopened';

    /** @return BelongsTo<Ticket, $this> */
    public function ticket(): BelongsTo
    {
        return $this->belongsTo(Ticket::class);
    }

    /** @return BelongsTo<TicketAttachment, $this> */
    public function proof(): BelongsTo
    {
        return $this->belongsTo(TicketAttachment::class, 'proof_attachment_id');
    }
}
