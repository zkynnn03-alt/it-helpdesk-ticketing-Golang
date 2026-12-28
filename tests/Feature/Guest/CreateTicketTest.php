<?php

use App\Models\Category;
use App\Models\Ticket;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

beforeEach(function () {
    Category::factory()->create(['name' => 'HARDWARE', 'is_active' => true]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/categories' => fn () => Http::response([
            'data' => Category::active()
                ->orderByRaw("CASE WHEN name = 'OTHER' THEN 1 ELSE 0 END")
                ->orderBy('name')
                ->get(['id', 'name', 'description'])
                ->toArray(),
        ]),
        'http://127.0.0.1:6060/api/v1/tickets' => function (Request $request) {
            $data = $request->data();
            $errors = [];
            if (trim((string) ($data['reporter_name'] ?? '')) === '') {
                $errors['reporter_name'] = 'Nama pelapor wajib diisi.';
            }
            if (! in_array($data['reporter_department'] ?? '', [
                'TRL', 'TKDN', 'Invoicing', 'Admin', 'Marketing', 'Inspector', 'HSE', 'Manager',
            ], true)) {
                $errors['reporter_department'] = 'Pilih departemen/bagian dari daftar yang tersedia.';
            }
            if (mb_strlen(trim((string) ($data['description'] ?? ''))) < 10) {
                $errors['description'] = 'Ringkasan kendala minimal 10 karakter untuk kejelasan penanganan.';
            }
            if (! Category::query()->whereKey($data['category_id'] ?? 0)->where('is_active', true)->exists()) {
                $errors['category_id'] = 'Kategori yang dipilih tidak valid atau sudah tidak aktif.';
            }
            if ($errors !== []) {
                return Http::response(['errors' => $errors], 422);
            }

            return Http::response([
                'id' => 72,
                'ticket_number' => 'TKT-20261123-0001',
                'title' => $data['description'],
                'reporter_name' => $data['reporter_name'],
                'created_at' => '2026-11-23T09:00:00+07:00',
                'notifiable_user_ids' => [],
                'unread_count' => 0,
            ], 201);
        },
        'http://127.0.0.1:6060/api/v1/tickets/*/receipt' => Http::response([
            'ticket_number' => 'TKT-20261123-0001',
            'title' => 'Komputer tidak menyala sejak pagi.',
            'reporter_name' => 'Ahmad Dahlan',
            'created_at' => '2026-11-23T09:00:00+07:00',
        ]),
    ]);
});

test('halaman beranda guest dapat diakses tanpa login', function () {
    $response = $this->get('/');

    $response->assertOk();
});

test('halaman formulir buat tiket dapat diakses', function () {
    $response = $this->get('/buat-tiket');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('guest/create-ticket')
            ->where('departments', [
                'TRL',
                'TKDN',
                'Invoicing',
                'Admin',
                'Marketing',
                'Inspector',
                'HSE',
                'Manager',
            ]));
    Http::assertSent(fn (Request $request) => $request->url() === 'http://127.0.0.1:6060/api/v1/categories'
        && $request->method() === 'GET');
});

test('kategori OTHER ditampilkan paling bawah pada formulir buat tiket', function () {
    Category::factory()->create(['name' => 'OTHER', 'is_active' => true]);
    Category::factory()->create(['name' => 'NETWORK', 'is_active' => true]);

    $this->get('/buat-tiket')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('categories.0.name', 'HARDWARE')
            ->where('categories.1.name', 'NETWORK')
            ->where('categories.2.name', 'OTHER'));
});

test('guest dapat membuat tiket kendala dengan data yang valid', function () {
    $category = Category::first();

    $response = $this->post('/buat-tiket', [
        'reporter_name' => 'Ahmad Dahlan',
        'reporter_department' => 'TRL',
        'reporter_floor' => 'Lantai 2',
        'location' => 'Meja 08',
        'category_id' => $category->id,
        'description' => 'Komputer tidak mau menyala setelah mati lampu. Komputer di meja saya mati total tidak ada lampu indikator sama sekali sejak tadi pagi.',
    ]);

    $ticketNumber = 'TKT-20261123-0001';
    expect(Ticket::query()->count())->toBe(0);

    $response->assertRedirect(route('guest.tickets.success', ['ticket_number' => $ticketNumber]));
    $response->assertSessionHas('success', "Tiket {$ticketNumber} berhasil dibuat.");
    Http::assertSent(fn (Request $request) => $request->url() === 'http://127.0.0.1:6060/api/v1/tickets'
        && $request->method() === 'POST');
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request['category_id'] === $category->id
        && $request['ip_address'] === '127.0.0.1');
});

test('halaman konfirmasi tiket mengambil receipt dari backend Go', function () {
    $response = $this->get('/tiket/TKT-20261123-0001/sukses');

    $response->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('guest/ticket-success')
            ->where('ticket.ticket_number', 'TKT-20261123-0001')
            ->where('ticket.reporter_name', 'Ahmad Dahlan')
            ->where('ticket.created_at', '23 Nov 2026, 09:00'));
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/tickets/TKT-20261123-0001/receipt');
});

test('validasi gagal jika field wajib tidak diisi', function () {
    $response = $this->post('/buat-tiket', [
        'reporter_name' => '',
        'reporter_department' => '',
        'description' => 'pendek',
        'category_id' => 999999,
    ]);

    $response->assertSessionHasErrors([
        'reporter_name',
        'reporter_department',
        'description',
        'category_id',
    ]);
});

test('guest hanya dapat memilih departemen yang tersedia', function () {
    $response = $this->post('/buat-tiket', [
        'reporter_name' => 'Ahmad Dahlan',
        'reporter_department' => 'Departemen bebas',
        'category_id' => Category::first()->id,
        'description' => 'Komputer tidak dapat dinyalakan sejak pagi tadi.',
    ]);

    $response->assertSessionHasErrors(['reporter_department']);
});
