<?php

use App\Models\User;

const GO_RBAC_ACCESS_SESSION = 'ddddddddddddddddddddddddddddddddddddddddddd';

test('Go session without user or role permission is denied before calling admin APIs', function () {
    fakeGoRBACApi(['view tickets'], []);

    $this->withUnencryptedCookie('helpdesk_session', GO_RBAC_ACCESS_SESSION)
        ->get('/admin/users')
        ->assertStatus(403);
});

test('Go session without role-management permission is denied', function () {
    fakeGoRBACApi(['manage users'], []);

    $this->withUnencryptedCookie('helpdesk_session', GO_RBAC_ACCESS_SESSION)
        ->get('/admin/roles')
        ->assertStatus(403);
});

test('Laravel-only identity cannot access RBAC pages', function () {
    $user = User::factory()->create();

    $this->actingAsLaravelOnly($user)->get('/admin/users')->assertRedirect('/login');
    $this->actingAsLaravelOnly($user)->get('/admin/roles')->assertRedirect('/login');
    $this->actingAsLaravelOnly($user)->get('/admin/permissions')->assertRedirect('/login');
});
