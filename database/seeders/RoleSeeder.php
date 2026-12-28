<?php

namespace Database\Seeders;

use App\Models\User;
use Illuminate\Database\Seeder;
use Spatie\Permission\Models\Role;

class RoleSeeder extends Seeder
{
    public function run(): void
    {
        $superadmin = Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
        Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
        Role::firstOrCreate(['name' => 'Pemantau', 'guard_name' => 'web']);

        $admin = User::where('email', 'admin@helpdesk.local')->first();
        if ($admin) {
            $admin->assignRole('Superadmin');
        }
    }
}
