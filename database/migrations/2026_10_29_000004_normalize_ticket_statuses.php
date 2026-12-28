<?php

use App\Support\TicketStatusNormalizer;
use Illuminate\Database\Migrations\Migration;

return new class extends Migration
{
    /**
     * Normalisasi data status lama ke empat status operasional.
     *
     * Pemetaan:
     * - Assigned    -> In Progress
     * - Closed      -> Resolved (resolved_at diisi dari closed_at bila kosong)
     *
     * Baris status lama tidak dihapus; hanya dinonaktifkan. Histori lama
     * dipertahankan, dan perubahan status dicatat sebagai histori sistem
     * agar jejak audit tetap jelas.
     */
    public function up(): void
    {
        app(TicketStatusNormalizer::class)->run(recordHistory: true);
    }

    /**
     * Tidak ada pembalikan otomatis: status lama sudah tidak aktif dan
     * pemetaan Assigned/Closed tidak dapat dibedakan lagi setelah migrasi.
     * Data tetap aman; gunakan backup bila perlu rollback manual.
     */
    public function down(): void
    {
        // Sengaja no-op.
    }
};
