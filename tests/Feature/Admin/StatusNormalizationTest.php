<?php

use App\Models\Category;
use App\Models\Status;
use App\Models\Ticket;
use App\Models\TicketHistory;
use App\Support\StatusWorkflow;
use App\Support\TicketStatusNormalizer;

beforeEach(function () {
    $this->category = Category::factory()->create(['name' => 'HARDWARE', 'is_active' => true]);

    $this->legacyAssigned = Status::create([
        'name' => Status::NAME_ASSIGNED,
        'order' => 101,
        'color_token' => 'purple',
        'color_hex' => '#7C3AED',
        'is_active' => true,
    ]);

    $this->legacyClosed = Status::create([
        'name' => Status::NAME_CLOSED,
        'order' => 102,
        'color_token' => 'neutral',
        'color_hex' => '#64748B',
        'is_active' => true,
    ]);
});

test('normalisasi memetakan status lama ke empat status operasional', function () {
    $assignedTicket = Ticket::factory()->create([
        'category_id' => $this->category->id,
        'status_id' => $this->legacyAssigned->id,
        'closed_at' => null,
        'resolved_at' => null,
    ]);

    $closedAt = now()->subDays(2)->startOfMinute();

    $closedTicket = Ticket::factory()->create([
        'category_id' => $this->category->id,
        'status_id' => $this->legacyClosed->id,
        'closed_at' => $closedAt,
        'resolved_at' => null,
        'resolution_notes' => 'Sudah diperbaiki.',
    ]);

    app(TicketStatusNormalizer::class)->run();

    $inProgress = Status::where('name', Status::NAME_IN_PROGRESS)->firstOrFail();
    $resolved = Status::where('name', Status::NAME_RESOLVED)->firstOrFail();

    expect($assignedTicket->refresh()->status_id)->toBe($inProgress->id)
        ->and($closedTicket->refresh()->status_id)->toBe($resolved->id)
        ->and($closedTicket->resolved_at?->timestamp)->toBe($closedAt->timestamp);

    expect($this->legacyAssigned->refresh()->is_active)->toBeFalse()
        ->and($this->legacyClosed->refresh()->is_active)->toBeFalse()
        ->and($this->legacyAssigned->order)->toBeGreaterThanOrEqual(201)
        ->and($this->legacyClosed->order)->toBeGreaterThanOrEqual(201);

    $canonical = Status::whereIn('system_key', array_keys(StatusWorkflow::canonicalStatuses()))
        ->orderBy('order')
        ->get();

    $canonicalNames = array_map(
        fn (array $config) => $config['name'],
        array_values(StatusWorkflow::canonicalStatuses()),
    );

    expect($canonical->pluck('name')->all())
        ->toBe($canonicalNames)
        ->and($canonical->pluck('system_key')->all())
        ->toBe(array_keys(StatusWorkflow::canonicalStatuses()))
        ->and($canonical->every(fn (Status $status) => $status->is_active))->toBeTrue();
});

test('setiap tiket yang dinormalisasi mendapat satu histori sistem', function () {
    $assignedTicket = Ticket::factory()->create([
        'category_id' => $this->category->id,
        'status_id' => $this->legacyAssigned->id,
    ]);

    $closedTicket = Ticket::factory()->create([
        'category_id' => $this->category->id,
        'status_id' => $this->legacyClosed->id,
        'closed_at' => now()->subDay(),
    ]);

    app(TicketStatusNormalizer::class)->run();

    $assignedHistory = TicketHistory::where('ticket_id', $assignedTicket->id)
        ->where('action', TicketHistory::ACTION_STATUS_CHANGED)
        ->where('old_value', Status::NAME_ASSIGNED)
        ->sole();

    $closedHistory = TicketHistory::where('ticket_id', $closedTicket->id)
        ->where('action', TicketHistory::ACTION_STATUS_CHANGED)
        ->where('old_value', Status::NAME_CLOSED)
        ->sole();

    expect($assignedHistory->actor_name)->toBe('Sistem')
        ->and($assignedHistory->new_value)->toBe(Status::NAME_IN_PROGRESS)
        ->and($closedHistory->new_value)->toBe(Status::NAME_RESOLVED);
});

test('menjalankan normalisasi dua kali tidak menggandakan histori', function () {
    $ticket = Ticket::factory()->create([
        'category_id' => $this->category->id,
        'status_id' => $this->legacyAssigned->id,
    ]);

    app(TicketStatusNormalizer::class)->run();

    $historyCount = TicketHistory::where('ticket_id', $ticket->id)
        ->where('action', TicketHistory::ACTION_STATUS_CHANGED)
        ->count();

    app(TicketStatusNormalizer::class)->run();

    expect(TicketHistory::where('ticket_id', $ticket->id)
        ->where('action', TicketHistory::ACTION_STATUS_CHANGED)
        ->count())->toBe($historyCount);
});
