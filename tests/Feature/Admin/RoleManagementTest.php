<?php

use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Http;

const GO_ROLE_MANAGEMENT_SESSION = 'ccccccccccccccccccccccccccccccccccccccccccc';

test('role index and permission options are loaded from Go', function () {
    fakeGoRBACApi(['manage roles'], [
        'GET /api/v1/admin/roles' => [
            'status' => 200,
            'body' => [
                'data' => [[
                    'id' => 4,
                    'name' => 'IT Staff',
                    'permissions' => [['id' => 1, 'name' => 'view tickets']],
                ]],
                'links' => [['url' => null, 'label' => '1', 'active' => true]],
                'total' => 1,
                'from' => 1,
                'to' => 1,
                'current_page' => 1,
                'last_page' => 1,
            ],
        ],
        'GET /api/v1/admin/roles/permission-options' => [
            'status' => 200,
            'body' => ['data' => [['id' => 1, 'name' => 'view tickets']]],
        ],
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_ROLE_MANAGEMENT_SESSION)
        ->get('/admin/roles?keyword=IT%20Staff');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/roles/index')
            ->where('roles.data.0.name', 'IT Staff')
            ->where('roles.data.0.permissions.0.name', 'view tickets')
            ->where('permissions.0.name', 'view tickets')
            ->where('filters.keyword', 'IT Staff'));
});

test('role creation sends role and permissions to Go', function () {
    fakeGoRBACApi(['manage roles'], [
        'POST /api/v1/admin/roles' => [
            'status' => 201,
            'body' => [
                'id' => 8,
                'name' => 'Helpdesk Manager',
                'permissions' => [['id' => 1, 'name' => 'view tickets']],
            ],
        ],
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_ROLE_MANAGEMENT_SESSION)
        ->post('/admin/roles', [
            'name' => 'Helpdesk Manager',
            'permissions' => ['1'],
        ]);

    $response->assertRedirect(route('admin.roles.index'))
        ->assertSessionHas('success', 'Role Helpdesk Manager berhasil ditambahkan.');
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && parse_url($request->url(), PHP_URL_PATH) === '/api/v1/admin/roles'
        && $request->data()['permissions'] === ['1']);
});

test('role edit data is sourced from Go', function () {
    fakeGoRBACApi(['manage roles'], [
        'GET /api/v1/admin/roles/4' => [
            'status' => 200,
            'body' => [
                'id' => 4,
                'name' => 'IT Staff',
                'permissions' => [['id' => 1, 'name' => 'view tickets']],
            ],
        ],
        'GET /api/v1/admin/roles/permission-options' => [
            'status' => 200,
            'body' => ['data' => [['id' => 1, 'name' => 'view tickets']]],
        ],
    ]);

    $this->withUnencryptedCookie('helpdesk_session', GO_ROLE_MANAGEMENT_SESSION)
        ->get('/admin/roles/4/edit')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/roles/edit')
            ->where('role.id', 4)
            ->where('role.permissions.0.name', 'view tickets')
            ->where('permissions.0.name', 'view tickets'));
});

test('role update writes permission assignments to Go', function () {
    fakeGoRBACApi(['manage roles'], [
        'PUT /api/v1/admin/roles/4' => [
            'status' => 200,
            'body' => [
                'id' => 4,
                'name' => 'IT Support',
                'permissions' => [['id' => 1, 'name' => 'view tickets']],
            ],
        ],
    ]);

    $response = $this->withUnencryptedCookie('helpdesk_session', GO_ROLE_MANAGEMENT_SESSION)
        ->put('/admin/roles/4', [
            'name' => 'IT Support',
            'permissions' => ['1'],
        ]);

    $response->assertRedirect(route('admin.roles.index'))
        ->assertSessionHas('success', 'Role IT Support berhasil diperbarui.');
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'PUT'
        && parse_url($request->url(), PHP_URL_PATH) === '/api/v1/admin/roles/4'
        && $request->hasHeader('Cookie', 'helpdesk_session='.GO_ROLE_MANAGEMENT_SESSION)
        && $request->hasHeader('X-CSRF-Token', str_repeat('b', 43))
        && $request->data()['permissions'] === ['1']);
});

test('role permission validation errors from Go are mapped to the form', function () {
    fakeGoRBACApi(['manage roles'], [
        'POST /api/v1/admin/roles' => [
            'status' => 422,
            'body' => ['errors' => ['name' => 'Role sudah terdaftar.']],
        ],
    ]);

    $response = $this->from('/admin/roles/create')
        ->withUnencryptedCookie('helpdesk_session', GO_ROLE_MANAGEMENT_SESSION)
        ->post('/admin/roles', ['name' => 'IT Staff', 'permissions' => []]);

    $response->assertRedirect('/admin/roles/create')
        ->assertSessionHasErrors(['name' => 'Role sudah terdaftar.']);
});

test('protected Superadmin role deletion keeps the existing flash message', function () {
    fakeGoRBACApi(['manage roles'], [
        'DELETE /api/v1/admin/roles/1' => [
            'status' => 409,
            'body' => ['error' => 'protected_role'],
        ],
    ]);

    $this->withUnencryptedCookie('helpdesk_session', GO_ROLE_MANAGEMENT_SESSION)
        ->delete('/admin/roles/1')
        ->assertRedirect(route('admin.roles.index'))
        ->assertSessionHas('error', 'Role Superadmin tidak dapat dihapus.');
});
