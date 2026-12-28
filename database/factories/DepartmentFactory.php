<?php

namespace Database\Factories;

use App\Models\Department;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Department>
 */
class DepartmentFactory extends Factory
{
    protected $model = Department::class;

    /**
     * Define the model's default state.
     *
     * @return array<string, mixed>
     */
    public function definition(): array
    {
        return [
            'name' => $this->faker->unique()->randomElement(['IT', 'HR', 'Keuangan', 'Operasional', 'Pemasaran', 'Lainnya']),
            'code' => $this->faker->unique()->regexify('[A-Z]{2,4}'),
            'description' => $this->faker->sentence(),
            'is_active' => true,
        ];
    }
}
