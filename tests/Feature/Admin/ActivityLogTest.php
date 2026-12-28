<?php

use App\Models\ActivityLog;
use App\Models\Category;
use App\Models\Department;
use App\Models\Status;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Permission;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    Permission::firstOrCreate(['name' => 'view activity log', 'guard_name' => 'web']);

    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
    $this->admin->assignRole('Superadmin');
    $this->admin->givePermissionTo(['view activity log']);
});

test('pencatatan activity log untuk tiket admin didelegasikan ke Go tanpa duplikasi observer Laravel', function () {
    $category = Category::factory()->create(['name' => 'HARDWARE']);
    $status = Status::where('name', Status::NAME_OPEN)->firstOrFail();
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets' => Http::response([
            'id' => 42,
            'ticket_number' => 'TKT-20261124-0001',
            'notifiable_user_ids' => [],
            'unread_count' => 0,
        ], 201),
    ]);

    $response = $this->actingAs($this->admin)->post('/admin/tiket', [
        'reporter_name' => 'Ahmad Dahlan',
        'reporter_department' => 'IT',
        'category_id' => $category->id,
        'status_id' => $status->id,
        'title' => 'Laptop tidak nyala',
        'description' => 'Laptop tidak bisa dihidupkan.',
    ]);

    $response->assertRedirect(route('admin.tickets.show', 42));
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets'
        && $request['actor_id'] === $this->admin->id
        && $request['actor_type'] === 'Superadmin');
    expect(ActivityLog::query()->count())->toBe(0);
});

test('operasi departemen didelegasikan ke Go tanpa observer Laravel mencatat activity log ganda', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/departments' => Http::response(['id' => 15], 201),
        'http://127.0.0.1:6060/api/v1/admin/master/departments/15' => function (Request $request) {
            if ($request->method() === 'PUT') {
                return Http::response(null, 204);
            }

            return Http::response(['deleted' => true, 'name' => 'Pemasaran']);
        },
    ]);

    $this->actingAs($this->admin)->post('/admin/master/departemen', [
        'name' => 'Teknologi Informasi',
        'code' => 'IT',
        'description' => 'Divisi IT',
    ])->assertSessionHas('success');

    $this->from('/admin/master/departemen')->put('/admin/master/departemen/15', [
        'name' => 'Sumber Daya Manusia',
        'code' => 'HR',
        'description' => 'Divisi SDM',
        'is_active' => true,
    ])->assertSessionHas('success');

    $this->from('/admin/master/departemen')->delete('/admin/master/departemen/15')
        ->assertSessionHas('success');

    expect(ActivityLog::query()->count())->toBe(0)
        ->and(Department::query()->count())->toBe(0);
});

test('halaman activity log dapat diakses superadmin', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/activity-logs*' => Http::response([
            'logs' => [
                'data' => [[
                    'id' => 1,
                    'user_id' => $this->admin->id,
                    'user' => ['id' => $this->admin->id, 'name' => $this->admin->name],
                    'action' => 'ticket_created',
                    'subject_type' => Ticket::class,
                    'subject_id' => 1,
                    'description' => 'Test log',
                    'old_values' => null,
                    'new_values' => null,
                    'created_at' => now()->toISOString(),
                ]],
                'links' => [
                    ['url' => null, 'label' => '&laquo; Previous', 'active' => false],
                    ['url' => '/admin/logs/activity', 'label' => '1', 'active' => true],
                    ['url' => null, 'label' => 'Next &raquo;', 'active' => false],
                ],
                'total' => 1,
                'from' => 1,
                'to' => 1,
            ],
            'users' => [['id' => $this->admin->id, 'name' => $this->admin->name]],
            'actions' => ['ticket_created'],
        ]),
    ]);

    $response = $this->actingAs($this->admin)->get('/admin/logs/activity');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/activity-logs/index')
            ->where('logs.data.0.description', 'Test log')
            ->where('users.0.id', $this->admin->id)
            ->where('actions.0', 'ticket_created'));
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/activity-logs?page=1'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('tamu tidak dapat mengakses halaman activity log', function () {
    $response = $this->get('/admin/logs/activity');

    $response->assertRedirect('/login');
});
