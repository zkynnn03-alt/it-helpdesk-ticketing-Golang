<?php

namespace Database\Seeders;

use App\Models\Department;
use Illuminate\Database\Seeder;

class DepartmentSeeder extends Seeder
{
    public function run(): void
    {
        $departments = [
            ['name' => 'Teknologi Informasi', 'code' => 'IT', 'description' => 'Divisi Teknologi Informasi dan Sistem'],
            ['name' => 'Sumber Daya Manusia', 'code' => 'HR', 'description' => 'Divisi Sumber Daya Manusia dan Administrasi'],
            ['name' => 'Keuangan', 'code' => 'FIN', 'description' => 'Divisi Keuangan dan Akuntansi'],
            ['name' => 'Operasional', 'code' => 'OPS', 'description' => 'Divisi Operasional dan Logistik'],
            ['name' => 'Pemasaran', 'code' => 'MKT', 'description' => 'Divisi Pemasaran dan Penjualan'],
            ['name' => 'Lainnya', 'code' => 'OTH', 'description' => 'Departemen lainnya yang tidak termasuk dalam daftar di atas'],
        ];

        foreach ($departments as $dept) {
            Department::firstOrCreate(
                ['name' => $dept['name']],
                [
                    'code' => $dept['code'],
                    'description' => $dept['description'],
                    'is_active' => true,
                ]
            );
        }
    }
}
