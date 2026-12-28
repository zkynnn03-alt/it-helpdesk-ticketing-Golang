<?php

use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

beforeEach(function () {
    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
});

test('superadmin dapat melihat daftar departemen dari Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/departments' => Http::response([
            'data' => [['id' => 1, 'name' => 'Teknologi Informasi', 'code' => 'IT', 'is_active' => true, 'tickets_count' => 0]],
        ]),
    ]);

    $this->actingAs($this->admin)
        ->get('/admin/master/departemen')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('admin/master/departments')
            ->where('departments.0.name', 'Teknologi Informasi'));
});

test('superadmin dapat menambah, memperbarui, dan menonaktifkan departemen lewat Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/departments' => Http::response(['id' => 10], 201),
        'http://127.0.0.1:6060/api/v1/admin/master/departments/10' => Http::response(null, 204),
    ]);

    $this->actingAs($this->admin)->post('/admin/master/departemen', [
        'name' => 'Teknologi Informasi',
        'code' => 'IT',
        'description' => 'Divisi Teknologi Informasi',
    ])->assertSessionHas('success');

    $this->from('/admin/master/departemen')
        ->put('/admin/master/departemen/10', [
            'name' => 'Sumber Daya Manusia',
            'code' => 'HR',
            'description' => 'Divisi SDM',
            'is_active' => false,
        ])->assertSessionHas('success');

    Http::assertSent(fn (Request $request) => $request->method() === 'PUT'
        && str_ends_with($request->url(), '/api/v1/admin/master/departments/10')
        && $request['name'] === 'Sumber Daya Manusia'
        && $request['is_active'] === false);
});

test('departemen yang digunakan tiket ditolak oleh Go saat dihapus', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/departments/10' => Http::response([
            'error' => 'master_data_in_use',
            'name' => 'Operasional',
            'ticket_count' => 2,
        ], 409),
    ]);

    $this->actingAs($this->admin)
        ->from('/admin/master/departemen')
        ->delete('/admin/master/departemen/10')
        ->assertSessionHas('error', "Departemen 'Operasional' tidak dapat dihapus karena sudah digunakan oleh tiket yang ada.");
});

test('superadmin dapat menghapus departemen yang tidak digunakan lewat Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/departments/11' => Http::response([
            'deleted' => true,
            'name' => 'Pemasaran',
        ]),
    ]);

    $this->actingAs($this->admin)
        ->from('/admin/master/departemen')
        ->delete('/admin/master/departemen/11')
        ->assertSessionHas('success', "Departemen 'Pemasaran' berhasil dihapus.");
});

test('validasi duplikat departemen dari Go diteruskan ke form', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/departments' => Http::response([
            'errors' => ['name' => 'Nama departemen sudah terdaftar.'],
        ], 422),
    ]);

    $this->actingAs($this->admin)
        ->from('/admin/master/departemen')
        ->post('/admin/master/departemen', ['name' => 'IT'])
        ->assertSessionHasErrors(['name' => 'Nama departemen sudah terdaftar.']);
});

test('tamu tidak dapat mengakses halaman departemen', function () {
    $this->get('/admin/master/departemen')->assertRedirect('/login');
});
