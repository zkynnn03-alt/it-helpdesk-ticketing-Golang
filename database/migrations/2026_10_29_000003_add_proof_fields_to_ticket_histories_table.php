<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('ticket_histories', function (Blueprint $table): void {
            $table->foreignId('proof_attachment_id')
                ->nullable()
                ->after('new_value')
                ->constrained('ticket_attachments')
                ->restrictOnDelete();
            $table->text('resolution_notes')->nullable()->after('proof_attachment_id');
        });
    }

    public function down(): void
    {
        Schema::table('ticket_histories', function (Blueprint $table): void {
            $table->dropForeign(['proof_attachment_id']);
            $table->dropColumn(['proof_attachment_id', 'resolution_notes']);
        });
    }
};
