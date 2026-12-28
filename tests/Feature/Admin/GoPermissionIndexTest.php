<?php

use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Http;

const GO_PERMISSION_INDEX_SESSION = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';

beforeEach(function () {
    config([
        'services.go_backend.url' => 'http://127.0.0.1:6060',
        'services.go_backend.api_key' => 'internal-test-key',
    ]);
});

test('permission index receives its paginated data from Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/auth/session' => Http::response([
            'user' => [
                'id' => 7,
                'name' => 'Budi',
                'email' => 'budi@example.test',
                'roles' => ['Superadmin'],
                'permissions' => ['view activity log'],
            ],
            'csrf_token' => 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
        ]),
        'http://127.0.0.1:6060/api/v1/admin/notifications/unread-count*' => Http::response([
            'unread_count' => 0,
        ]),
        'http://127.0.0.1:6060/api/v1/admin/permissions*' => Http::response([
            'data' => [
                ['id' => 1, 'name' => 'manage users'],
                ['id' => 2, 'name' => 'view activity log'],
            ],
            'links' => [
                ['url' => null, 'label' => '&laquo; Previous', 'active' => false],
                ['url' => '/admin/permissions', 'label' => '1', 'active' => true],
                ['url' => null, 'label' => 'Next &raquo;', 'active' => false],
            ],
            'total' => 2,
            'from' => 1,
            'to' => 2,
        ]),
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_PERMISSION_INDEX_SESSION)
        ->get('/admin/permissions?page=1');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('permissions.data.0.name', 'manage users')
            ->where('permissions.total', 2));
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'GET'
        && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/permissions?')
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request->hasHeader('Cookie', 'helpdesk_session='.GO_PERMISSION_INDEX_SESSION)
        && $request->hasHeader('X-CSRF-Token', 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'));
    Http::assertNotSent(fn (ClientRequest $request) => str_contains(
        $request->url(),
        '/api/v1/admin/notifications/unread-count',
    ));
});
