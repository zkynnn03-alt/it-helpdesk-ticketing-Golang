<?php

use App\Models\User;
use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'Pemantau', 'guard_name' => 'web']);

    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
    $this->admin->assignRole('Superadmin');

    $this->pic = User::factory()->create(['name' => 'Andi PIC']);
    $this->pic->assignRole('IT Staff');

    $this->otherStaff = User::factory()->create(['name' => 'Citra IT Staff']);
    $this->otherStaff->assignRole('IT Staff');

    $this->observer = User::factory()->create(['name' => 'Dewi Pemantau']);
    $this->observer->assignRole('Pemantau');
});

test('PIC dapat memperbarui tiket dan Go menerima durasi lock yang dikonfigurasi', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $response = $this->actingAs($this->pic)->put('/admin/tiket/42', [
        'status_id' => 2,
        'priority_id' => 3,
        'pic_id' => $this->pic->id,
        'note' => 'Pengecekan awal selesai.',
    ]);

    $response->assertRedirect(route('admin.tickets.show', 42));
    $response->assertSessionHas('success');
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'PUT'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42'
        && $request['actor_id'] === $this->pic->id
        && $request['actor_type'] === 'IT Staff'
        && $request['lock_minutes'] === 30);
});

test('konflik lock dari Go ditampilkan sebagai pesan error pada form edit', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'message' => 'Tiket sedang ditangani oleh Andi PIC.',
        ], 409),
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/resolve' => Http::response([
            'message' => 'Tiket sedang ditangani oleh Andi PIC.',
        ], 409),
    ]);

    $this->actingAs($this->otherStaff)
        ->from('/admin/tiket/42/edit')
        ->put('/admin/tiket/42', [
            'status_id' => 2,
            'pic_id' => $this->otherStaff->id,
        ])
        ->assertRedirect('/admin/tiket/42/edit')
        ->assertSessionHas('error', 'Tiket sedang ditangani oleh Andi PIC.');

    $this->actingAs($this->admin)
        ->from('/admin/tiket/42/edit')
        ->post('/admin/tiket/42/selesaikan', [
            'proof_photo' => fakeProofImage('bukti.png'),
            'resolution_notes' => 'Mencoba menyelesaikan tanpa mengambil alih.',
        ])
        ->assertRedirect('/admin/tiket/42/edit')
        ->assertSessionHas('error', 'Tiket sedang ditangani oleh Andi PIC.');
});

test('halaman edit menampilkan status lock dari Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42*' => Http::response([
            'ticket' => [
                'id' => 42,
                'ticket_number' => 'TKT-20261117-0001',
                'title' => 'Printer bermasalah',
                'description' => 'Printer offline.',
                'reporter_name' => 'Pelapor',
                'reporter_department' => 'Marketing',
                'priority_id' => null,
                'status_id' => 2,
                'can_be_resolved' => true,
                'histories' => [],
            ],
            'priorities' => [],
            'statuses' => [],
            'allowed_status_ids' => [2],
            'departments' => [],
            'picUsers' => [],
            'lock' => [
                'is_locked' => true,
                'is_expired' => false,
                'is_terminal' => false,
                'is_owner' => false,
                'locked_by' => ['id' => $this->pic->id, 'name' => $this->pic->name],
                'can_edit' => false,
                'can_take_over' => false,
                'can_force_take_over' => true,
                'lock_minutes' => 30,
            ],
        ]),
    ]);

    $this->actingAs($this->admin)
        ->get('/admin/tiket/42/edit')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('lock.can_edit', false)
            ->where('lock.can_force_take_over', true));
});

test('Superadmin dapat melepas lock PIC lain melalui Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/take-over' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $this->actingAs($this->admin)
        ->post('/admin/tiket/42/ambil-alih')
        ->assertSessionHas('success');

    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/take-over'
        && $request['actor_id'] === $this->admin->id
        && $request['actor_type'] === 'Superadmin');
});

test('IT Staff tidak dapat memakai aksi ambil alih khusus Superadmin', function () {
    $this->actingAs($this->otherStaff)
        ->post('/admin/tiket/42/ambil-alih')
        ->assertForbidden();
});

test('pemantau tidak dapat mengakses form pembaruan tiket', function () {
    $this->actingAs($this->observer)
        ->get('/admin/tiket/42/edit')
        ->assertForbidden();
});

test('tiket yang dibuat Superadmin dan IT Staff diteruskan ke Go sesuai aktor', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets' => function (ClientRequest $request) {
            if ($request['actor_type'] === 'IT Staff' && $request['pic_id'] !== $request['actor_id']) {
                return Http::response([
                    'message' => 'IT Staff hanya dapat membuat tiket dengan dirinya sendiri sebagai PIC.',
                ], 403);
            }

            return Http::response([
                'id' => 900,
                'ticket_number' => 'TKT-20261117-0001',
                'notifiable_user_ids' => [],
                'unread_count' => 0,
            ], 201);
        },
    ]);

    $this->actingAs($this->admin)->post('/admin/tiket', [
        'reporter_name' => 'Dewi Lestari',
        'reporter_department' => 'Marketing',
        'category_id' => 1,
        'priority_id' => 2,
        'pic_id' => $this->pic->id,
        'title' => 'Laptop tidak bisa terhubung ke jaringan',
        'description' => 'Karyawan melaporkan laptop tidak mendapat koneksi internet.',
    ])->assertRedirect(route('admin.tickets.show', 900));

    $this->actingAs($this->otherStaff)
        ->from(route('admin.tickets.create'))
        ->post('/admin/tiket', [
            'reporter_name' => 'Dewi Lestari',
            'reporter_department' => 'Marketing',
            'category_id' => 1,
            'priority_id' => 2,
            'pic_id' => $this->pic->id,
            'title' => 'Laptop tidak bisa terhubung ke jaringan',
            'description' => 'Karyawan melaporkan laptop tidak mendapat koneksi internet.',
        ])
        ->assertRedirect(route('admin.tickets.create'))
        ->assertSessionHas('error');

    $this->actingAs($this->otherStaff)->post('/admin/tiket', [
        'reporter_name' => 'Dewi Lestari',
        'reporter_department' => 'Marketing',
        'category_id' => 1,
        'priority_id' => 2,
        'pic_id' => $this->otherStaff->id,
        'title' => 'Printer tidak dapat mencetak',
        'description' => 'Printer di lantai 5 menampilkan status offline.',
    ])->assertRedirect(route('admin.tickets.show', 900));
});
