<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Penanda peran status yang stabil terhadap perubahan nama.
     *
     * Status bawaan tidak lagi dikunci dari CRUD, sehingga alur tiket tidak
     * boleh bergantung pada nama yang dapat diganti kapan saja. Kolom ini
     * menyimpan peran sistem (open, in_progress, waiting, resolved) dan tetap
     * null untuk status tambahan buatan Superadmin.
     */
    public function up(): void
    {
        Schema::table('statuses', function (Blueprint $table) {
            $table->string('system_key', 30)->nullable()->unique()->after('name');
        });

        $systemKeys = [
            'Open' => 'open',
            'In Progress' => 'in_progress',
            'Waiting' => 'waiting',
            'Resolved' => 'resolved',
        ];

        foreach ($systemKeys as $name => $systemKey) {
            DB::table('statuses')
                ->where('name', $name)
                ->update(['system_key' => $systemKey]);
        }
    }

    public function down(): void
    {
        Schema::table('statuses', function (Blueprint $table) {
            $table->dropUnique(['system_key']);
            $table->dropColumn('system_key');
        });
    }
};
