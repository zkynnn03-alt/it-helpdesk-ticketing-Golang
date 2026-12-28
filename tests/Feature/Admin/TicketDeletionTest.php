<?php

use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);

    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
    $this->admin->assignRole('Superadmin');

    $this->staff = User::factory()->create(['name' => 'Andi IT Staff']);
    $this->staff->assignRole('IT Staff');
});

test('superadmin deletion delegates to Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $this->actingAs($this->admin)
        ->delete('/admin/tiket/42')
        ->assertRedirect(route('admin.tickets.index'))
        ->assertSessionHas('success', 'Tiket TKT-20261117-0001 berhasil dihapus.');

    Http::assertSent(fn (Request $request) => $request->method() === 'DELETE'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42'
        && $request['actor_id'] === $this->admin->id
        && $request['actor_type'] === 'Superadmin'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('missing ticket in Go returns 404 on deletion', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'error' => 'ticket_not_found',
        ], 404),
    ]);

    $this->actingAs($this->admin)
        ->delete('/admin/tiket/42')
        ->assertNotFound();
});

test('tombol hapus hanya tersedia untuk superadmin di daftar tiket', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/options' => Http::response([
            'categories' => [],
            'departments' => [],
            'priorities' => [],
            'statuses' => [],
            'picUsers' => [],
        ]),
        'http://127.0.0.1:6060/api/v1/admin/tickets*' => Http::response([
            'data' => [],
            'links' => [],
            'total' => 0,
            'from' => null,
            'to' => null,
        ]),
    ]);

    $this->actingAs($this->admin)
        ->get('/admin/tiket')
        ->assertInertia(fn ($page) => $page->where('canDelete', true));

    $this->actingAs($this->staff)
        ->get('/admin/tiket')
        ->assertInertia(fn ($page) => $page->where('canDelete', false));
});

test('it staff tidak dapat menghapus tiket', function () {
    $this->actingAs($this->staff)
        ->delete('/admin/tiket/42')
        ->assertForbidden();
});

test('tamu diarahkan ke login saat mencoba menghapus tiket', function () {
    $this->delete('/admin/tiket/42')
        ->assertRedirect('/login');
});
