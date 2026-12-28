<?php

use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    config([
        'services.go_backend.url' => 'http://127.0.0.1:6060',
        'services.go_backend.api_key' => 'internal-test-key',
    ]);

    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    $this->admin = User::factory()->create();
    $this->admin->assignRole('Superadmin');
});

test('halaman notifikasi mengambil data milik pengguna dari Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/notifications*' => Http::response([
            'notifications' => [
                'data' => [[
                    'id' => '123e4567-e89b-12d3-a456-426614174000',
                    'type' => 'App\\Notifications\\NewTicketNotification',
                    'read_at' => null,
                    'created_at' => now()->toISOString(),
                    'data' => [
                        'ticket_id' => 42,
                        'ticket_number' => 'TKT-20261124-0001',
                        'title' => 'Laptop bermasalah',
                        'reporter_name' => 'Budi',
                        'action' => 'created',
                        'message' => 'Tiket baru dibuat',
                        'url' => '/admin/tiket/42',
                    ],
                ]],
                'current_page' => 2,
                'from' => 21,
                'last_page' => 2,
                'links' => [],
                'next_page_url' => null,
                'prev_page_url' => '/admin/notifikasi?page=1',
                'total' => 21,
                'unread_count' => 3,
            ],
            'unread_count' => 3,
        ]),
    ]);

    $response = $this->actingAs($this->admin)->get('/admin/notifikasi?page=2');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/notifications')
            ->where('notifications.current_page', 2)
            ->where('notifications.data.0.data.ticket_number', 'TKT-20261124-0001')
            ->where('unread_count', 3));
    Http::assertSent(function (Request $request): bool {
        parse_str((string) parse_url($request->url(), PHP_URL_QUERY), $query);

        return $request->method() === 'GET'
            && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/notifications?')
            && (int) ($query['user_id'] ?? 0) === $this->admin->id
            && (int) ($query['page'] ?? 0) === 2
            && $request->hasHeader('Authorization', 'Bearer internal-test-key');
    });
});

test('aksi baca satu notifikasi diteruskan ke Go dengan identitas pengguna', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/notifications/unread-count*' => Http::response(['unread_count' => 1]),
        'http://127.0.0.1:6060/api/v1/admin/notifications/*/read' => Http::response(null, 204),
    ]);

    $response = $this->actingAs($this->admin)
        ->patch('/admin/notifikasi/123e4567-e89b-12d3-a456-426614174000/baca');

    $response->assertNoContent();
    Http::assertSent(fn (Request $request) => $request->method() === 'PATCH'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/notifications/123e4567-e89b-12d3-a456-426614174000/read'
        && $request['user_id'] === $this->admin->id
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('aksi baca semua notifikasi diteruskan ke Go dengan identitas pengguna', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/notifications/unread-count*' => Http::response(['unread_count' => 1]),
        'http://127.0.0.1:6060/api/v1/admin/notifications/read-all' => Http::response(null, 204),
    ]);

    $response = $this->actingAs($this->admin)->patch('/admin/notifikasi/semua-baca');

    $response->assertNoContent();
    Http::assertSent(fn (Request $request) => $request->method() === 'PATCH'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/notifications/read-all'
        && $request['user_id'] === $this->admin->id
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});
