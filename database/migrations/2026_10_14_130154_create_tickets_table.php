<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('tickets', function (Blueprint $table) {
            $table->id();
            $table->string('ticket_number', 25)->unique();
            $table->string('reporter_name', 100);
            $table->string('reporter_department', 100);
            $table->string('reporter_floor', 50)->nullable();
            $table->string('location', 100)->nullable();
            $table->string('title', 200);
            $table->text('description');
            $table->foreignId('category_id')->constrained('categories');
            $table->foreignId('priority_id')->nullable()->constrained('priorities');
            $table->foreignId('status_id')->constrained('statuses');
            $table->string('created_by_name', 100);
            $table->enum('created_by_type', ['Guest', 'Superadmin']);
            $table->string('updated_by_name', 100)->nullable();
            $table->string('pic_name', 100)->nullable();
            $table->text('resolution_notes')->nullable();
            $table->timestamp('resolved_at')->nullable();
            $table->timestamp('closed_at')->nullable();
            $table->timestamps();

            $table->index('status_id');
            $table->index('priority_id');
            $table->index('category_id');
            $table->index('pic_name');
            $table->index('created_at');
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('tickets');
    }
};
