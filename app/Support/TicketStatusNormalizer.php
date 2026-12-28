<?php

namespace App\Support;

use App\Models\Status;
use App\Models\TicketHistory;
use Illuminate\Support\Facades\DB;

class TicketStatusNormalizer
{
    /**
     * Normalisasi data status lama ke empat status operasional.
     *
     * Pemetaan:
     * - Assigned -> In Progress
     * - Closed   -> Resolved (resolved_at diisi dari closed_at bila kosong)
     *
     * Baris status lama tidak dihapus; hanya dinonaktifkan dan dipindahkan
     * urutannya agar tidak bentrok dengan unique index. Histori lama tetap
     * utuh; setiap tiket yang berubah mendapat satu baris histori sistem.
     */
    public function run(bool $recordHistory = true): void
    {
        DB::transaction(function () use ($recordHistory): void {
            $canonical = $this->ensureCanonicalStatuses();

            $inProgressName = (string) Status::query()->whereKey($canonical[Status::KEY_IN_PROGRESS])->value('name');
            $resolvedName = (string) Status::query()->whereKey($canonical[Status::KEY_RESOLVED])->value('name');

            $legacyMapping = [
                Status::NAME_ASSIGNED => [
                    'id' => $canonical[Status::KEY_IN_PROGRESS],
                    'name' => $inProgressName,
                    'resolved' => false,
                ],
                Status::NAME_CLOSED => [
                    'id' => $canonical[Status::KEY_RESOLVED],
                    'name' => $resolvedName,
                    'resolved' => true,
                ],
            ];

            foreach ($legacyMapping as $legacyName => $mapping) {
                $legacyId = (int) DB::table('statuses')->where('name', $legacyName)->value('id');

                if ($legacyId === 0) {
                    continue;
                }

                $this->remapTickets(
                    fromId: $legacyId,
                    toId: $mapping['id'],
                    fromName: $legacyName,
                    toName: $mapping['name'],
                    resolvedTarget: $mapping['resolved'],
                    recordHistory: $recordHistory,
                );
            }

            // Tiket Resolved lama yang belum punya resolved_at tetap diisi
            // dari closed_at agar tanggal penyelesaian tidak hilang.
            DB::table('tickets')
                ->whereNull('resolved_at')
                ->whereNotNull('closed_at')
                ->where('status_id', $canonical[Status::KEY_RESOLVED])
                ->update(['resolved_at' => DB::raw('closed_at')]);

            $this->assignOrder($canonical);
            $this->deactivateLegacyStatuses($canonical);
        });
    }

    /**
     * Pastikan empat status sistem ada dan aktif.
     *
     * Status dicari lewat system_key agar perubahan nama tidak membuat
     * duplikat. Nama lama tetap diadopsi bila system_key belum terisi.
     *
     * @return array<string, int>
     */
    private function ensureCanonicalStatuses(): array
    {
        $ids = [];

        foreach (StatusWorkflow::canonicalStatuses() as $systemKey => $config) {
            $status = Status::query()->where('system_key', $systemKey)->first()
                ?? Status::query()->whereNull('system_key')->where('name', $config['name'])->first();

            if ($status === null) {
                $status = new Status([
                    'name' => $config['name'],
                    'order' => $config['order'],
                    'color_token' => $config['color_token'],
                    'color_hex' => $config['color_hex'],
                ]);
            }

            $status->system_key = $systemKey;
            $status->is_active = true;

            if (blank($status->color_hex)) {
                $status->color_hex = $config['color_hex'];
            }

            $status->save();

            $ids[$systemKey] = $status->id;
        }

        return $ids;
    }

    /**
     * Pindahkan seluruh tiket dari status lama ke status sistem.
     */
    private function remapTickets(int $fromId, int $toId, string $fromName, string $toName, bool $resolvedTarget, bool $recordHistory): void
    {
        $tickets = DB::table('tickets')
            ->where('status_id', $fromId)
            ->get(['id', 'closed_at', 'updated_at']);

        foreach ($tickets as $ticket) {
            $updates = ['status_id' => $toId];

            if ($resolvedTarget && $ticket->closed_at !== null) {
                $updates['resolved_at'] = DB::raw('COALESCE(resolved_at, closed_at)');
            }

            DB::table('tickets')->where('id', $ticket->id)->update($updates);

            if (! $recordHistory) {
                continue;
            }

            TicketHistory::create([
                'ticket_id' => $ticket->id,
                'actor_name' => 'Sistem',
                'actor_type' => 'Superadmin',
                'action' => TicketHistory::ACTION_STATUS_CHANGED,
                'field_changed' => 'status',
                'old_value' => $fromName,
                'new_value' => $toName,
                'created_at' => now(),
            ]);
        }
    }

    /**
     * Atur urutan status: status sistem 1-4, status lain dipindah ke 201+.
     *
     * @param  array<string, int>  $canonical
     */
    private function assignOrder(array $canonical): void
    {
        $config = StatusWorkflow::canonicalStatuses();

        $needsShift = collect($config)->contains(
            fn (array $item, string $systemKey) => (int) DB::table('statuses')->where('id', $canonical[$systemKey])->value('order') !== $item['order']
        );

        if ($needsShift) {
            // Geser dulu semua urutan < 100 agar target 1-4 bebas dari bentrok.
            DB::table('statuses')
                ->where('order', '<', 100)
                ->update(['order' => DB::raw('`order` + 100')]);
        }

        foreach ($config as $systemKey => $item) {
            DB::table('statuses')
                ->where('id', $canonical[$systemKey])
                ->update(['order' => $item['order']]);
        }

        $legacyIds = DB::table('statuses')
            ->whereNotIn('id', array_values($canonical))
            ->orderBy('id')
            ->pluck('id');

        foreach ($legacyIds as $index => $id) {
            DB::table('statuses')->where('id', $id)->update(['order' => 201 + $index]);
        }
    }

    /**
     * Nonaktifkan status di luar empat status sistem tanpa menghapusnya.
     *
     * @param  array<string, int>  $canonical
     */
    private function deactivateLegacyStatuses(array $canonical): void
    {
        DB::table('statuses')
            ->whereNotIn('id', array_values($canonical))
            ->update(['is_active' => false]);
    }
}
