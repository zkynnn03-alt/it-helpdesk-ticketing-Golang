<?php

namespace Database\Seeders;

use App\Models\Category;
use Illuminate\Database\Seeder;

class CategorySeeder extends Seeder
{
    public function run(): void
    {
        $categories = [
            [
                'name' => 'HARDWARE',
                'description' => 'Kendala terkait perangkat keras: komputer, laptop, monitor, printer, dan periferal lainnya.',
            ],
            [
                'name' => 'NETWORK',
                'description' => 'Kendala jaringan: LAN, Wi-Fi, koneksi internet, dan infrastruktur jaringan.',
            ],
            [
                'name' => 'SOFTWARE',
                'description' => 'Kendala perangkat lunak: aplikasi, instalasi, lisensi, dan bug.',
            ],
            [
                'name' => 'ACCOUNT & ACCESS',
                'description' => 'Kendala akun, kata sandi, hak akses, dan manajemen pengguna.',
            ],
            [
                'name' => 'SYSTEM',
                'description' => 'Kendala sistem atau aplikasi internal perusahaan.',
            ],
            [
                'name' => 'REQUEST',
                'description' => 'Permintaan instalasi, konfigurasi, atau pengadaan perangkat.',
            ],
            [
                'name' => 'OTHER',
                'description' => 'Kendala atau permintaan lain yang tidak termasuk kategori di atas.',
            ],
        ];

        foreach ($categories as $category) {
            Category::firstOrCreate(['name' => $category['name']], $category);
        }
    }
}
