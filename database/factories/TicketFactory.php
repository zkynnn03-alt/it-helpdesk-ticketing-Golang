<?php

namespace Database\Factories;

use App\Models\Category;
use App\Models\Priority;
use App\Models\Status;
use App\Models\Ticket;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Ticket>
 */
class TicketFactory extends Factory
{
    protected $model = Ticket::class;

    public function definition(): array
    {
        $createdByType = $this->faker->randomElement(['Guest', 'Superadmin']);

        return [
            'ticket_number' => 'TKT-'.now()->format('Ymd').'-'.str_pad((string) $this->faker->unique()->numberBetween(1, 9999), 4, '0', STR_PAD_LEFT),
            'reporter_name' => $this->faker->name(),
            'reporter_department' => $this->faker->randomElement(['IT', 'HR', 'Finance', 'Operations', 'Marketing', 'Procurement']),
            'reporter_floor' => $this->faker->optional()->randomElement(['Lantai 1', 'Lantai 2', 'Lantai 3', 'Lantai 4']),
            'location' => $this->faker->optional()->randomElement(['Ruang Server', 'Area Umum', 'Ruang Rapat', 'Lobby']),
            'title' => $this->faker->sentence(6),
            'description' => $this->faker->paragraph(3),
            'category_id' => Category::query()->inRandomOrder()->value('id') ?? Category::factory(),
            'priority_id' => $this->faker->optional(0.8)->randomElement(Priority::pluck('id')->toArray()),
            'status_id' => Status::defaultForNewTicket()?->id ?? Status::factory(),
            'created_by_name' => $this->faker->name(),
            'created_by_type' => $createdByType,
            'updated_by_name' => $this->faker->optional()->name(),
            'pic_id' => null,
            'resolution_notes' => null,
            'resolved_at' => null,
            'closed_at' => null,
        ];
    }

    /**
     * Tiket baru dari Guest — status Open, belum ada PIC/prioritas.
     */
    public function guestCreated(): static
    {
        return $this->state(function () {
            $openStatus = Status::defaultForNewTicket();

            return [
                'status_id' => $openStatus?->id ?? Status::factory()->state([
                    'name' => Status::NAME_OPEN,
                    'system_key' => Status::KEY_OPEN,
                ]),
                'priority_id' => null,
                'pic_id' => null,
                'created_by_type' => 'Guest',
                'updated_by_name' => null,
            ];
        });
    }

    /**
     * Tiket yang dibuat Superadmin atas nama karyawan.
     */
    public function adminCreated(): static
    {
        return $this->state(fn () => [
            'created_by_type' => 'Superadmin',
        ]);
    }

    /**
     * Tiket yang sudah diselesaikan.
     */
    public function resolved(): static
    {
        return $this->state(function () {
            $resolvedStatus = Status::resolveTarget();

            return [
                'status_id' => $resolvedStatus?->id ?? Status::factory()->state([
                    'name' => Status::NAME_RESOLVED,
                    'system_key' => Status::KEY_RESOLVED,
                ]),
                'resolution_notes' => fake()->paragraph(),
                'resolved_at' => now()->subHours(fake()->numberBetween(1, 72)),
            ];
        });
    }
}
