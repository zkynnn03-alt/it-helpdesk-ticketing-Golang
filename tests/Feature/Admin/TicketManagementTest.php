<?php

use App\Models\Category;
use App\Models\Priority;
use App\Models\Status;
use App\Models\Ticket;
use App\Models\TicketHistory;
use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);

    $this->admin = User::factory()->create([
        'name' => 'Budi Superadmin',
        'email' => 'admin@helpdesk.local',
    ]);
    $this->admin->assignRole('Superadmin');

    $this->category = Category::factory()->create(['name' => 'HARDWARE', 'is_active' => true]);
    $this->priorityLow = Priority::factory()->create(['name' => 'Low', 'level' => 1, 'color_token' => 'neutral']);
    $this->priorityHigh = Priority::factory()->create(['name' => 'High', 'level' => 3, 'color_token' => 'amber']);

    // Empat status kanonik sudah dibuat oleh migrasi normalisasi status.
    $this->statusOpen = Status::where('name', Status::NAME_OPEN)->firstOrFail();
    $this->statusInProgress = Status::where('name', Status::NAME_IN_PROGRESS)->firstOrFail();
    $this->statusResolved = Status::where('name', Status::NAME_RESOLVED)->firstOrFail();

    config(['services.go_backend.api_key' => 'internal-test-key']);
    Http::fake([
        'http://127.0.0.1:6060/api/v1/auth/session' => Http::response([
            'user' => [
                'id' => $this->admin->id,
                'name' => $this->admin->name,
                'email' => $this->admin->email,
                'roles' => ['Superadmin'],
                'permissions' => [],
            ],
            'csrf_token' => str_repeat('b', 43),
        ]),
        'http://127.0.0.1:6060/api/v1/admin/tickets*' => function (Request $request) {
            if ($request->method() === 'POST' && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets') {
                return Http::response([
                    'id' => 42,
                    'ticket_number' => 'TKT-20261123-0001',
                    'notifiable_user_ids' => [],
                    'unread_count' => 0,
                ], 201);
            }
            if ($request->method() === 'GET' && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/options') {
                return Http::response([
                    'categories' => Category::active()->get(['id', 'name', 'description'])->toArray(),
                    'departments' => [],
                    'priorities' => Priority::active()->get(['id', 'name', 'level', 'color_token', 'color_hex'])->toArray(),
                    'statuses' => Status::active()->get(['id', 'name', 'system_key', 'order', 'color_token', 'color_hex'])->toArray(),
                    'picUsers' => User::role(['Superadmin', 'IT Staff'])->orderBy('name')->get(['id', 'name'])->toArray(),
                ]);
            }
            if ($request->method() === 'POST' && preg_match('~/api/v1/admin/tickets/\d+/resolve$~', $request->url()) === 1) {
                return Http::response(['ticket_number' => 'TKT-20261125-0001']);
            }
            if ($request->method() === 'POST' && preg_match('~/api/v1/admin/tickets/\d+/reopen$~', $request->url()) === 1) {
                return Http::response([
                    'errors' => ['note' => 'Catatan harus berupa teks.'],
                ], 422);
            }
            if ($request->method() === 'GET' && preg_match('~/api/v1/admin/tickets/\d+(?:\?.*)?$~', $request->url()) === 1) {
                return Http::response([
                    'ticket' => [
                        'id' => 42,
                        'ticket_number' => 'TKT-20261123-0001',
                        'title' => 'Printer bermasalah',
                        'description' => 'Printer tidak merespons.',
                        'reporter_name' => 'Dewi Lestari',
                        'reporter_department' => 'Pemasaran',
                        'pic' => null,
                        'priority_id' => null,
                        'status_id' => 1,
                        'resolution_notes' => null,
                        'status' => [
                            'id' => 1,
                            'name' => 'Open',
                            'color_token' => 'blue',
                            'color_hex' => '#2563EB',
                        ],
                        'can_be_resolved' => true,
                        'histories' => [],
                    ],
                    'priorities' => [],
                    'statuses' => [[
                        'id' => 1,
                        'name' => 'Open',
                        'order' => 1,
                        'color_token' => 'blue',
                    ]],
                    'allowed_status_ids' => [1],
                    'departments' => [],
                    'picUsers' => [],
                    'lock' => [
                        'is_locked' => false,
                        'is_expired' => false,
                        'is_terminal' => false,
                        'is_owner' => false,
                        'locked_by' => null,
                        'locked_at' => null,
                        'expires_at' => null,
                        'can_edit' => true,
                        'can_take_over' => false,
                        'can_force_take_over' => false,
                        'lock_minutes' => 30,
                    ],
                ]);
            }
            if ($request->method() === 'PUT' && preg_match('~/api/v1/admin/tickets/\d+$~', $request->url()) === 1) {
                return Http::response(['ticket_number' => 'TKT-20261123-0001']);
            }

            $query = Ticket::with([
                'category:id,name',
                'priority:id,name,level,color_token,color_hex',
                'status:id,name,order,color_token,color_hex',
                'pic:id,name',
                'department:id,name,code',
            ])->latest('id')->paginate(15)->withQueryString();

            return Http::response($query->toArray());
        },
    ]);
});

test('tamu tidak dapat mengakses halaman manajemen tiket admin', function () {
    $response = $this->get('/admin/tiket');

    $response->assertRedirect('/login');
});

test('superadmin dapat melihat daftar tiket (AC-04 & AC-13)', function () {
    Ticket::factory()->create([
        'title' => 'Monitor Samsung bergaris merah',
        'category_id' => $this->category->id,
        'status_id' => $this->statusOpen->id,
    ]);

    $response = $this->actingAs($this->admin)->get('/admin/tiket');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('admin/tickets/index')
        ->has('tickets.data', 1)
        ->where('tickets.data.0.title', 'Monitor Samsung bergaris merah')
        ->has('categories', 1)
        ->has('priorities', 2)
        ->has('statuses')
        ->has('picUsers', 1)
    );
    Http::assertSent(fn (Request $request) => $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets?page=1'
        && $request->header('Authorization') === ['Bearer internal-test-key']);
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/options'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('form tiket admin memuat seluruh opsi dari backend Go', function () {
    $response = $this->actingAs($this->admin)->get('/admin/tiket/buat');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('admin/tickets/create')
        ->has('categories', 1)
        ->has('priorities', 2)
        ->has('statuses')
        ->has('picUsers', 1));
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/options'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('detail tiket admin memuat data dari backend Go tanpa model tiket Laravel', function () {
    $response = $this->actingAs($this->admin)->get('/admin/tiket/42');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('admin/tickets/show')
        ->where('ticket.id', 42)
        ->where('ticket.ticket_number', 'TKT-20261123-0001')
        ->where('ticket.title', 'Printer bermasalah')
        ->where('lock.lock_minutes', 30));
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/tickets/42?actor_id='.$this->admin->id)
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('form edit tiket admin memuat detail, opsi status, dan lock dari Go tanpa mencari tiket di Laravel', function () {
    $response = $this->withUnencryptedCookie('helpdesk_session', str_repeat('a', 43))
        ->get('/admin/tiket/42/edit');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('admin/tickets/edit')
        ->where('ticket.id', 42)
        ->where('ticket.status.name', 'Open')
        ->where('allowedStatusIds', [1])
        ->where('canBeResolved', true)
        ->where('lock.can_edit', true));
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/tickets/42?actor_id='.$this->admin->id)
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
    expect(Ticket::query()->count())->toBe(0);
});

test('pembaruan tiket admin tidak melakukan persistence Laravel', function () {
    $response = $this->withUnencryptedCookie('helpdesk_session', str_repeat('a', 43))
        ->put('/admin/tiket/42', [
            'status_id' => '1',
            'priority_id' => '',
            'pic_id' => '',
            'note' => 'Pemeriksaan awal selesai.',
        ]);

    $response->assertRedirect(route('admin.tickets.show', 42));
    $response->assertSessionHas('success');
    Http::assertSent(fn (Request $request) => $request->method() === 'PUT'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['status_id'] === '1'
        && $request['note'] === 'Pemeriksaan awal selesai.');
    expect(Ticket::query()->count())->toBe(0)
        ->and(TicketHistory::query()->count())->toBe(0);
});

test('penyelesaian tiket meneruskan ID ke Go tanpa mencari model tiket Laravel', function () {
    $response = $this->withUnencryptedCookie('helpdesk_session', str_repeat('a', 43))
        ->post('/admin/tiket/42/selesaikan', [
            'resolution_notes' => 'Perangkat sudah kembali berfungsi.',
            'note' => 'Diuji oleh pelapor.',
        ]);

    $response->assertRedirect(route('admin.tickets.show', 42))
        ->assertSessionHas('success', 'Tiket TKT-20261125-0001 berhasil diselesaikan.');
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/resolve'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['actor_id'] === $this->admin->id
        && $request['resolution_notes'] === 'Perangkat sudah kembali berfungsi.');
    expect(Ticket::query()->count())->toBe(0)
        ->and(TicketHistory::query()->count())->toBe(0);
});

test('reopen Go meneruskan tipe note tanpa validasi Laravel lebih dahulu', function () {
    $response = $this->withUnencryptedCookie('helpdesk_session', str_repeat('a', 43))
        ->post('/admin/tiket/42/buka-kembali', ['note' => 123]);

    Http::assertSent(fn (Request $request) => $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen');
    $response->assertRedirect()
        ->assertSessionHasErrors('note');
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen'
        && $request['note'] === 123);
    expect(Ticket::query()->count())->toBe(0);
});

test('superadmin dapat membuat tiket atas nama karyawan (AC-05)', function () {
    $response = $this->actingAs($this->admin)->post('/admin/tiket', [
        'reporter_name' => 'Dewi Lestari',
        'reporter_department' => 'Pemasaran',
        'reporter_floor' => 'Lantai 1',
        'location' => 'Meja Depan',
        'category_id' => $this->category->id,
        'priority_id' => $this->priorityHigh->id,
        'pic_id' => $this->admin->id,
        'title' => 'Laptop tidak bisa konek internet kabel',
        'description' => 'Karyawan melapor langsung via telepon, butuh penanganan segera.',
    ]);

    $response->assertRedirect(route('admin.tickets.show', 42));
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['reporter_name'] === 'Dewi Lestari'
        && $request['category_id'] === $this->category->id
        && $request['priority_id'] === $this->priorityHigh->id
        && $request['pic_id'] === $this->admin->id
        && $request['actor_id'] === $this->admin->id
        && $request['actor_type'] === 'Superadmin');
    expect(Ticket::query()->count())->toBe(0)
        ->and(TicketHistory::query()->count())->toBe(0);
});

test('pembuatan tiket admin didelegasikan ke Go tanpa persistensi tiket Laravel', function () {
    $this->statusOpen->update(['name' => 'Baru Masuk']);

    $this->actingAs($this->admin)->post('/admin/tiket', [
        'reporter_name' => 'Dewi Lestari',
        'reporter_department' => 'Pemasaran',
        'category_id' => $this->category->id,
        'title' => 'Laptop tidak bisa konek internet kabel',
        'description' => 'Karyawan melapor langsung via telepon, butuh penanganan segera.',
    ])->assertSessionHasNoErrors();

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets'
        && $request['status_id'] === null);
    expect(Ticket::query()->count())->toBe(0);
});
