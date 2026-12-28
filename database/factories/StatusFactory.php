<?php

namespace Database\Factories;

use App\Models\Status;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Status>
 */
class StatusFactory extends Factory
{
    protected $model = Status::class;

    public function definition(): array
    {
        return [
            // Factory membuat status tambahan, bukan status sistem.
            'name' => ucfirst($this->faker->unique()->words(2, true)),
            'system_key' => null,
            'order' => (int) Status::query()->max('order') + 1,
            'color_token' => 'neutral',
            'color_hex' => '#64748B',
            'is_active' => true,
        ];
    }
}
