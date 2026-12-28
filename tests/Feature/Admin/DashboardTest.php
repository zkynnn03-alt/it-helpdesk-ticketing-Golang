<?php

use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
    $this->admin->assignRole('Superadmin');
});

test('tamu tidak dapat mengakses dashboard superadmin', function () {
    $response = $this->get('/admin/dashboard');

    $response->assertRedirect('/login');
});

test('superadmin dapat mengambil dashboard dari backend Go (AC-15)', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/dashboard' => Http::response([
            'metrics' => [
                'total' => 17,
                'open' => 3,
                'in_progress' => 4,
                'waiting' => 2,
                'resolved' => 8,
                'unresolved' => 9,
                'urgent' => 5,
            ],
            'categoryBreakdown' => [['name' => 'NETWORK', 'count' => 6]],
            'urgentTickets' => [],
            'itTeam' => [
                [
                    'id' => 2,
                    'name' => 'Andi IT',
                    'role' => 'IT Staff',
                    'total_handled' => 2,
                    'in_progress' => 1,
                    'waiting' => 1,
                    'resolved' => 0,
                ],
            ],
            'workflowStatuses' => [
                'open' => ['name' => 'Open', 'color_hex' => '#2563EB'],
            ],
        ]),
    ]);

    $response = $this->actingAs($this->admin)->get('/admin/dashboard');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('admin/dashboard')
        ->where('metrics.total', 17)
        ->where('metrics.open', 3)
        ->where('metrics.unresolved', 9)
        ->where('categoryBreakdown.0.name', 'NETWORK')
        ->where('itTeam.0.name', 'Andi IT')
        ->where('itTeam.0.total_handled', 2)
        ->where('workflowStatuses.open.color_hex', '#2563EB')
    );
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/dashboard'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('dashboard mengembalikan 503 bila backend Go tidak tersedia', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/dashboard' => Http::response(['error' => 'unavailable'], 503),
    ]);

    $this->actingAs($this->admin)
        ->get('/admin/dashboard')
        ->assertStatus(503);
});

test('dashboard meneruskan status 403 bila backend Go menolak akses permission', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/dashboard' => Http::response(['error' => 'forbidden'], 403),
    ]);

    $this->actingAs($this->admin)
        ->get('/admin/dashboard')
        ->assertStatus(403);
});
