<?php

namespace Database\Seeders;

use Illuminate\Database\Seeder;

class DatabaseSeeder extends Seeder
{
    /**
     * Seed the application's database.
     *
     * Urutan seeding penting:
     * 1. Referensi master (categories, priorities, statuses) harus ada sebelum tickets.
     * 2. Users harus ada sebelum digunakan sebagai PIC.
     */
    public function run(): void
    {
        $this->call([
            CategorySeeder::class,
            PrioritySeeder::class,
            StatusSeeder::class,
            DepartmentSeeder::class,
            UserSeeder::class,
            RoleSeeder::class,
            PermissionSeeder::class,
        ]);
    }
}
