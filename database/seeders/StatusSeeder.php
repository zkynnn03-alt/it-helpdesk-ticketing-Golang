<?php

namespace Database\Seeders;

use App\Models\Status;
use App\Support\StatusWorkflow;
use Illuminate\Database\Seeder;

class StatusSeeder extends Seeder
{
    public function run(): void
    {
        // Status sistem dicari lewat system_key agar perubahan nama oleh
        // Superadmin tidak menghasilkan duplikat saat seeding diulang.
        foreach (StatusWorkflow::canonicalStatuses() as $systemKey => $config) {
            Status::firstOrCreate(
                ['system_key' => $systemKey],
                [
                    'name' => $config['name'],
                    'order' => $config['order'],
                    'color_token' => $config['color_token'],
                    'color_hex' => $config['color_hex'],
                    'is_active' => true,
                ],
            );
        }

        // Status tambahan bawaan untuk menandai tiket yang belum terselesaikan.
        // Bukan status inti: tetap dapat diubah atau dihapus lewat CRUD status.
        Status::firstOrCreate(
            ['name' => 'Unresolved'],
            [
                'order' => 5,
                'color_token' => 'red',
                'color_hex' => '#DC2626',
                'is_active' => true,
            ],
        );
    }
}
