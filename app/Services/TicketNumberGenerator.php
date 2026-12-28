<?php

namespace App\Services;

use App\Models\Ticket;
use Illuminate\Support\Facades\DB;

class TicketNumberGenerator
{
    /**
     * Menghasilkan nomor tiket unik dengan format TKT-YYYYMMDD-NNNN.
     *
     * Menggunakan database lock untuk menghindari duplikat nomor
     * ketika dua tiket dibuat secara bersamaan pada hari yang sama.
     */
    public function generate(): string
    {
        return DB::transaction(function () {
            // Share a stable allocator lock with the Go backend for this database.
            DB::table('statuses')->orderBy('id')->lockForUpdate()->first(['id']);

            $today = now()->format('Ymd');
            $prefix = "TKT-{$today}-";

            $lastTicket = Ticket::where('ticket_number', 'like', "{$prefix}%")
                ->lockForUpdate()
                ->orderBy('ticket_number', 'desc')
                ->first();

            $nextSequence = 1;

            if ($lastTicket !== null) {
                $parts = explode('-', $lastTicket->ticket_number);
                $lastSequence = (int) end($parts);
                $nextSequence = $lastSequence + 1;
            }

            return $prefix.str_pad((string) $nextSequence, 4, '0', STR_PAD_LEFT);
        });
    }
}
