<?php

use Carbon\Carbon;
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Run the migrations.
     */
    public function up(): void
    {
        Schema::table('tickets', function (Blueprint $table) {
            $table->timestamp('locked_at')->nullable()->after('pic_id');
            $table->timestamp('lock_expires_at')->nullable()->after('locked_at');
        });

        $this->backfillActiveLocks();
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        Schema::table('tickets', function (Blueprint $table) {
            $table->dropColumn(['locked_at', 'lock_expires_at']);
        });
    }

    /**
     * Beri masa lock 30 menit sejak pembaruan terakhir untuk tiket aktif
     * yang sudah memiliki PIC sebelum fitur lock diterapkan.
     */
    private function backfillActiveLocks(): void
    {
        DB::table('tickets')
            ->whereNotNull('pic_id')
            ->whereNotIn('status_id', function ($query): void {
                $query->select('id')
                    ->from('statuses')
                    ->whereIn('name', ['Resolved', 'Closed']);
            })
            ->select(['id', 'updated_at'])
            ->chunkById(500, function ($tickets): void {
                foreach ($tickets as $ticket) {
                    $updatedAt = Carbon::parse($ticket->updated_at);

                    DB::table('tickets')->where('id', $ticket->id)->update([
                        'locked_at' => $updatedAt,
                        'lock_expires_at' => $updatedAt->copy()->addMinutes(30),
                    ]);
                }
            });
    }
};
