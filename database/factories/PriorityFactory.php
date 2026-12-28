<?php

namespace Database\Factories;

use App\Models\Priority;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Priority>
 */
class PriorityFactory extends Factory
{
    protected $model = Priority::class;

    public function definition(): array
    {
        static $level = 0;
        $level++;

        return [
            'name' => $this->faker->randomElement(['Low', 'Medium', 'High', 'Critical']),
            'level' => $level,
            'color_token' => 'neutral',
            'color_hex' => '#64748B',
            'is_active' => true,
        ];
    }
}
