<?php

use App\Models\Category;
use App\Models\Priority;
use App\Models\Status;
use App\Models\Ticket;
use App\Services\TicketNumberGenerator;

beforeEach(function () {
    Category::factory()->create(['name' => 'HARDWARE']);
    Priority::factory()->create(['name' => 'Low', 'level' => 1, 'color_token' => 'neutral']);
    Status::where('name', Status::NAME_OPEN)->firstOrFail();
});

describe('TicketNumberGenerator', function () {
    test('menghasilkan nomor tiket dengan format yang benar', function () {
        $generator = new TicketNumberGenerator;
        $ticketNumber = $generator->generate();
        $today = now()->format('Ymd');

        expect($ticketNumber)->toMatch("/^TKT-{$today}-\d{4}$/");
    });

    test('nomor tiket pertama diawali dengan 0001', function () {
        $generator = new TicketNumberGenerator;
        $today = now()->format('Ymd');

        expect($generator->generate())->toBe("TKT-{$today}-0001");
    });

    test('nomor tiket bertambah secara berurutan', function () {
        $generator = new TicketNumberGenerator;
        $today = now()->format('Ymd');
        $category = Category::first();
        $status = Status::first();

        Ticket::factory()->create([
            'ticket_number' => "TKT-{$today}-0001",
            'category_id' => $category->id,
            'status_id' => $status->id,
            'priority_id' => null,
        ]);

        expect($generator->generate())->toBe("TKT-{$today}-0002");
    });

    test('menghasilkan nomor tiket yang unik dan berurutan saat tiket disimpan', function () {
        $generator = new TicketNumberGenerator;
        $category = Category::first();
        $status = Status::first();

        $numbers = [];
        for ($i = 0; $i < 5; $i++) {
            $number = $generator->generate();
            $numbers[] = $number;

            Ticket::factory()->create([
                'ticket_number' => $number,
                'category_id' => $category->id,
                'status_id' => $status->id,
                'priority_id' => null,
            ]);
        }

        expect($numbers)
            ->toHaveCount(5)
            ->and(array_unique($numbers))->toHaveCount(5);
    });
});
