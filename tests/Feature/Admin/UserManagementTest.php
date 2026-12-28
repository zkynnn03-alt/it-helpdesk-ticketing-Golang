<?php

use App\Models\User;
use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Http;

const GO_USER_MANAGEMENT_SESSION = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';

test('user index gets user and role data from Go', function () {
    fakeGoRBACApi(['manage users'], [
        'GET /api/v1/admin/users' => [
            'status' => 200,
            'body' => [
                'data' => [[
                    'id' => 12,
                    'name' => 'Siti',
                    'email' => 'siti@example.test',
                    'roles' => [['id' => 2, 'name' => 'IT Staff', 'permissions' => []]],
                ]],
                'links' => [['url' => null, 'label' => '1', 'active' => true]],
                'total' => 1,
                'from' => 1,
                'to' => 1,
                'current_page' => 1,
                'last_page' => 1,
            ],
        ],
        'GET /api/v1/admin/users/role-options' => [
            'status' => 200,
            'body' => ['data' => [['id' => 2, 'name' => 'IT Staff']]],
        ],
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_USER_MANAGEMENT_SESSION)
        ->get('/admin/users?keyword=Siti&role=IT%20Staff');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/users/index')
            ->where('users.data.0.name', 'Siti')
            ->where('users.total', 1)
            ->where('roles.0.name', 'IT Staff')
            ->where('filters.keyword', 'Siti')
            ->where('filters.role', 'IT Staff'));
});

test('user creation is validated and persisted through Go with the active session', function () {
    fakeGoRBACApi(['manage users'], [
        'POST /api/v1/admin/users' => [
            'status' => 201,
            'body' => [
                'id' => 13,
                'name' => 'Ahmad IT',
                'email' => 'ahmad@example.test',
                'roles' => [['id' => 2, 'name' => 'IT Staff', 'permissions' => []]],
            ],
        ],
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_USER_MANAGEMENT_SESSION)
        ->post('/admin/users', [
            'name' => 'Ahmad IT',
            'email' => 'ahmad@example.test',
            'password' => 'password123',
            'password_confirmation' => 'password123',
            'role' => 'IT Staff',
        ]);

    $response->assertRedirect(route('admin.users.index'))
        ->assertSessionHas('success', 'Pengguna Ahmad IT berhasil ditambahkan.');
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && parse_url($request->url(), PHP_URL_PATH) === '/api/v1/admin/users'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request->hasHeader('Cookie', 'helpdesk_session='.GO_USER_MANAGEMENT_SESSION)
        && $request->hasHeader('X-CSRF-Token', str_repeat('b', 43))
        && $request->data()['password'] === 'password123');
});

test('user edit details and roles are sourced from Go', function () {
    fakeGoRBACApi(['manage users'], [
        'GET /api/v1/admin/users/12' => [
            'status' => 200,
            'body' => [
                'id' => 12,
                'name' => 'Siti',
                'email' => 'siti@example.test',
                'roles' => [['id' => 2, 'name' => 'IT Staff', 'permissions' => []]],
            ],
        ],
        'GET /api/v1/admin/users/role-options' => [
            'status' => 200,
            'body' => ['data' => [['id' => 2, 'name' => 'IT Staff']]],
        ],
    ]);

    $this->withUnencryptedCookie('helpdesk_session', GO_USER_MANAGEMENT_SESSION)
        ->get('/admin/users/12/edit')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/users/edit')
            ->where('user.id', 12)
            ->where('user.roles.0.name', 'IT Staff')
            ->where('roles.0.name', 'IT Staff'));
});

test('user validation errors returned by Go are mapped to the existing form', function () {
    fakeGoRBACApi(['manage users'], [
        'POST /api/v1/admin/users' => [
            'status' => 422,
            'body' => ['errors' => ['email' => 'Email sudah terdaftar.']],
        ],
    ]);

    $response = $this->from('/admin/users/create')
        ->withUnencryptedCookie('helpdesk_session', GO_USER_MANAGEMENT_SESSION)
        ->post('/admin/users', [
            'name' => 'Ahmad IT',
            'email' => 'ahmad@example.test',
            'password' => 'password123',
            'password_confirmation' => 'password123',
            'role' => 'IT Staff',
        ]);

    $response->assertRedirect('/admin/users/create')
        ->assertSessionHasErrors(['email' => 'Email sudah terdaftar.']);
});

test('protected main administrator deletion keeps the existing flash message', function () {
    fakeGoRBACApi(['manage users'], [
        'DELETE /api/v1/admin/users/1' => [
            'status' => 409,
            'body' => ['error' => 'protected_user'],
        ],
    ]);

    $this->withUnencryptedCookie('helpdesk_session', GO_USER_MANAGEMENT_SESSION)
        ->delete('/admin/users/1')
        ->assertRedirect(route('admin.users.index'))
        ->assertSessionHas('error', 'Superadmin utama tidak dapat dihapus.');
});

test('Laravel-only identity cannot access user management', function () {
    $user = User::factory()->create();

    $this->actingAsLaravelOnly($user)->get('/admin/users')->assertRedirect('/login');
});
