<?php

namespace Database\Seeders;

use App\Models\Priority;
use Illuminate\Database\Seeder;

class PrioritySeeder extends Seeder
{
    public function run(): void
    {
        $priorities = [
            [
                'name' => 'Low',
                'level' => Priority::LEVEL_LOW,
                'color_token' => 'green',
                'color_hex' => '#16A34A',
            ],
            [
                'name' => 'Medium',
                'level' => Priority::LEVEL_MEDIUM,
                'color_token' => 'yellow',
                'color_hex' => '#EAB308',
            ],
            [
                'name' => 'High',
                'level' => Priority::LEVEL_HIGH,
                'color_token' => 'orange',
                'color_hex' => '#EA580C',
            ],
            [
                'name' => 'Critical',
                'level' => Priority::LEVEL_CRITICAL,
                'color_token' => 'red',
                'color_hex' => '#DC2626',
            ],
        ];

        foreach ($priorities as $priority) {
            $model = Priority::firstOrCreate(['name' => $priority['name']], $priority);

            $model->update([
                'level' => $priority['level'],
                'color_token' => $priority['color_token'],
                'color_hex' => $model->color_hex ?: $priority['color_hex'],
                'is_active' => true,
            ]);
        }
    }
}
