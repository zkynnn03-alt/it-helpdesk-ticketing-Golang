<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Tambah warna HEX sebagai sumber warna tunggal untuk status & prioritas.
     * color_token lama dipertahankan sebagai fallback kompatibilitas.
     */
    public function up(): void
    {
        Schema::table('statuses', function (Blueprint $table): void {
            $table->char('color_hex', 7)->nullable()->after('color_token');
        });

        Schema::table('priorities', function (Blueprint $table): void {
            $table->char('color_hex', 7)->nullable()->after('color_token');
        });

        $statusColors = [
            'Open' => '#2563EB',
            'In Progress' => '#F59E0B',
            'Waiting' => '#7C3AED',
            'Resolved' => '#16A34A',
            'Assigned' => '#7C3AED',
            'Closed' => '#64748B',
        ];

        foreach ($statusColors as $name => $hex) {
            DB::table('statuses')->where('name', $name)->update(['color_hex' => $hex]);
        }

        $priorityColors = [
            'Low' => '#16A34A',
            'Medium' => '#EAB308',
            'High' => '#EA580C',
            'Critical' => '#DC2626',
        ];

        foreach ($priorityColors as $name => $hex) {
            DB::table('priorities')->where('name', $name)->update(['color_hex' => $hex]);
        }

        DB::table('statuses')->whereNull('color_hex')->update(['color_hex' => '#64748B']);
        DB::table('priorities')->whereNull('color_hex')->update(['color_hex' => '#64748B']);
    }

    public function down(): void
    {
        Schema::table('statuses', function (Blueprint $table): void {
            $table->dropColumn('color_hex');
        });

        Schema::table('priorities', function (Blueprint $table): void {
            $table->dropColumn('color_hex');
        });
    }
};
