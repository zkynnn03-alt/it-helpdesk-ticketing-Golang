<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::dropIfExists('it_staff');

        Schema::table('tickets', function (Blueprint $table) {
            $table->dropIndex('tickets_pic_name_index');
            $table->dropColumn('pic_name');
            $table->foreignId('pic_id')->nullable()->after('department_id')->constrained('users')->nullOnDelete();
            $table->index('pic_id');
        });
    }

    public function down(): void
    {
        Schema::table('tickets', function (Blueprint $table) {
            $table->dropForeign(['pic_id']);
            $table->dropColumn('pic_id');
            $table->string('pic_name', 100)->nullable();
            $table->index('pic_name');
        });

        Schema::create('it_staff', function (Blueprint $table) {
            $table->id();
            $table->string('name', 100);
            $table->string('email', 150)->nullable();
            $table->string('phone', 20)->nullable();
            $table->boolean('is_active')->default(true);
            $table->timestamps();
            $table->unique('name');
            $table->index('is_active');
        });
    }
};
