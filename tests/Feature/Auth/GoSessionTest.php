<?php

use App\Models\User;
use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Http;

const GO_SESSION_TOKEN = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
const GO_CSRF_TOKEN = 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb';

beforeEach(function () {
    config([
        'services.go_backend.url' => 'http://127.0.0.1:6060',
        'services.go_backend.api_key' => 'internal-test-key',
    ]);
});

test('login web meminta Go membuat sesi dan meneruskan cookie tanpa membocorkan kredensial', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/auth/login' => Http::response([
            'user' => ['id' => 7, 'name' => 'Budi', 'email' => 'budi@example.test', 'roles' => ['Superadmin'], 'permissions' => []],
            'csrf_token' => GO_CSRF_TOKEN,
            'expires_at' => now()->addHour()->toISOString(),
        ], 200, [
            'Set-Cookie' => 'helpdesk_session='.GO_SESSION_TOKEN.'; Path=/; Max-Age=7200; HttpOnly; SameSite=Lax',
        ]),
    ]);

    $response = $this->post('/go-login', [
        'email' => 'budi@example.test',
        'password' => 'secret-password',
        'remember' => 'on',
    ]);

    $response->assertRedirect('/admin/dashboard')->assertHeader('Set-Cookie');
    expect($response->headers->get('Set-Cookie'))->toStartWith('helpdesk_session='.GO_SESSION_TOKEN.';');
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/auth/login'
        && $request['email'] === 'budi@example.test'
        && $request['password'] === 'secret-password'
        && $request['remember'] === true);
});

test('admin page identity and permission props are sourced from Go session', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/auth/session' => Http::response([
            'user' => [
                'id' => 7,
                'name' => 'Budi',
                'email' => 'budi@example.test',
                'roles' => ['Superadmin'],
                'permissions' => ['view tickets'],
            ],
            'csrf_token' => GO_CSRF_TOKEN,
        ]),
        'http://127.0.0.1:6060/api/v1/admin/notifications/unread-count*' => Http::response([
            'unread_count' => 0,
        ]),
        'http://127.0.0.1:6060/api/v1/admin/dashboard' => Http::response([
            'metrics' => [
                'total' => 0, 'open' => 0, 'in_progress' => 0, 'waiting' => 0,
                'resolved' => 0, 'unresolved' => 0, 'urgent' => 0,
            ],
            'categoryBreakdown' => [],
            'urgentTickets' => [],
            'itTeam' => [],
            'workflowStatuses' => [],
        ]),
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_SESSION_TOKEN)->get('/admin/dashboard');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('auth.user.id', 7)
            ->where('auth.user.roles.0', 'Superadmin')
            ->where('auth.user.permissions.0', 'view tickets'));
    Http::assertSent(fn (ClientRequest $request) => $request->url() === 'http://127.0.0.1:6060/api/v1/auth/session'
        && $request->hasHeader('Cookie', 'helpdesk_session='.GO_SESSION_TOKEN));
});

test('admin routes reject a Laravel-only authenticated user without a Go session', function () {
    $user = User::factory()->create();

    $response = $this->actingAsLaravelOnly($user)->get('/admin/dashboard');

    $response->assertRedirect('/login');
});

test('malformed Go session cookie is rejected before contacting the backend', function () {
    $response = $this->withUnencryptedCookie('helpdesk_session', 'invalid-token')->get('/admin/dashboard');

    $response->assertRedirect('/login');
    Http::assertNothingSent();
});

test('logout revokes the Go session using its CSRF token and expires the browser cookie', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/auth/session' => Http::response([
            'user' => [
                'id' => 7,
                'name' => 'Budi',
                'email' => 'budi@example.test',
                'roles' => ['Superadmin'],
                'permissions' => [],
            ],
            'csrf_token' => GO_CSRF_TOKEN,
        ]),
        'http://127.0.0.1:6060/api/v1/auth/logout' => Http::response(null, 204),
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_SESSION_TOKEN)->post('/go-logout');

    $response->assertRedirect('/login');
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/auth/logout'
        && $request->hasHeader('Cookie', 'helpdesk_session='.GO_SESSION_TOKEN)
        && $request->hasHeader('X-CSRF-Token', GO_CSRF_TOKEN));
});
