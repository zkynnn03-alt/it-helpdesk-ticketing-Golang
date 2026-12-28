<?php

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
        Schema::table('ticket_histories', function (Blueprint $table) {
            $table->enum('actor_type', ['Guest', 'Superadmin', 'IT Staff'])->change();
        });
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        DB::table('ticket_histories')
            ->where('actor_type', 'IT Staff')
            ->update(['actor_type' => 'Superadmin']);

        Schema::table('ticket_histories', function (Blueprint $table) {
            $table->enum('actor_type', ['Guest', 'Superadmin'])->change();
        });
    }
};
