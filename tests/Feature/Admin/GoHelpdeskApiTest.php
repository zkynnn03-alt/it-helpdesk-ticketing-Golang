<?php

use App\Models\Category;
use App\Models\Status;
use App\Models\Ticket;
use App\Models\TicketAttachment;
use App\Models\User;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\Client\Request;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\ValidationException;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    config([
        'services.go_backend.url' => 'http://127.0.0.1:6060',
        'services.go_backend.api_key' => 'internal-test-key',
    ]);
});

test('admin activity logs and filter options are loaded from Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/activity-logs*' => Http::response([
            'logs' => [
                'data' => [],
                'links' => [],
                'total' => 0,
                'from' => null,
                'to' => null,
            ],
            'users' => [['id' => 7, 'name' => 'Budi']],
            'actions' => ['ticket_updated'],
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->adminActivityLogs([
        'keyword' => 'printer',
        'user_id' => '7',
        'date_from' => '2026-11-01',
    ], 3);

    expect($result['logs']['total'])->toBe(0)
        ->and($result['users'])->toBe([['id' => 7, 'name' => 'Budi']])
        ->and($result['actions'])->toBe(['ticket_updated']);
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/activity-logs?')
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['keyword'] === 'printer'
        && $request['user_id'] === '7'
        && $request['date_from'] === '2026-11-01'
        && $request['page'] === '3');
});

test('admin ticket updates are sent to the internal Go API', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->updateAdminTicket(
        ticketId: 42,
        update: [
            'status_id' => '3',
            'priority_id' => '',
            'department_id' => null,
            'pic_id' => '7',
            'note' => 'Sudah diperiksa',
        ],
        actorId: 7,
        actorName: 'Budi',
        actorType: 'IT Staff',
        lockMinutes: 30,
    );

    expect($result)->toBe([
        'updated' => true,
        'ticket_number' => 'TKT-20261117-0001',
    ]);

    Http::assertSent(fn (Request $request) => $request->method() === 'PUT'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['actor_id'] === 7
        && $request['actor_type'] === 'IT Staff'
        && $request['status_id'] === '3'
        && $request['priority_id'] === ''
        && $request['department_id_provided'] === true
        && $request['pic_id'] === '7');
});

test('admin ticket create form options are loaded from Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/options' => Http::response([
            'categories' => [['id' => 1, 'name' => 'Hardware']],
            'departments' => [],
            'priorities' => [],
            'statuses' => [],
            'picUsers' => [],
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->adminTicketCreateOptions();

    expect($result['categories'])->toBe([['id' => 1, 'name' => 'Hardware']])
        ->and($result['picUsers'])->toBe([]);
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/options'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('admin ticket detail is loaded from Go with the authenticated actor ID', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42*' => Http::response([
            'ticket' => [
                'id' => 42,
                'histories' => [],
                'priority_id' => null,
                'status_id' => 1,
                'can_be_resolved' => true,
            ],
            'priorities' => [],
            'statuses' => [],
            'allowed_status_ids' => [1],
            'departments' => [],
            'picUsers' => [],
            'lock' => ['lock_minutes' => 30],
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->adminTicketDetail(42, 7);

    expect($result['ticket']['id'])->toBe(42)
        ->and($result['allowed_status_ids'])->toBe([1]);
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42?actor_id=7'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('admin ticket creation is sent to Go with trusted actor and returns notification recipients', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets' => Http::response([
            'id' => 42,
            'ticket_number' => 'TKT-20261123-0001',
            'notifiable_user_ids' => [7, 8],
            'unread_count' => 4,
        ], 201),
    ]);

    $result = app(GoHelpdeskApi::class)->createAdminTicket([
        'reporter_name' => 'Budi',
        'reporter_department' => 'Finance',
        'title' => 'Laptop problem',
        'description' => 'Laptop tidak dapat digunakan untuk bekerja.',
        'category_id' => '3',
        'department_id' => '5',
        'priority_id' => '',
    ], 7, 'Admin Budi', 'Superadmin', '203.0.113.10', 'Helpdesk browser');

    expect($result)->toBe([
        'created' => true,
        'id' => 42,
        'ticket_number' => 'TKT-20261123-0001',
        'notifiable_user_ids' => [7, 8],
        'unread_count' => 4,
    ]);
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['actor_id'] === 7
        && $request['actor_name'] === 'Admin Budi'
        && $request['actor_type'] === 'Superadmin'
        && $request['category_id'] === 3
        && $request['department_id'] === 5
        && $request['priority_id'] === null
        && $request['ip_address'] === '203.0.113.10'
        && $request['user_agent'] === 'Helpdesk browser');
});

test('guest ticket creation forwards request metadata to Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/tickets' => Http::response([
            'id' => 42,
            'ticket_number' => 'TKT-20261117-0001',
            'title' => 'Komputer tidak menyala.',
            'reporter_name' => 'Budi',
            'created_at' => '2026-11-17T09:00:00+07:00',
            'notifiable_user_ids' => [],
            'unread_count' => 0,
        ], 201),
    ]);

    $result = app(GoHelpdeskApi::class)->createGuestTicket([
        'reporter_name' => 'Budi',
        'reporter_department' => 'TRL',
        'category_id' => 1,
        'description' => 'Komputer tidak menyala.',
    ], '203.0.113.10', 'Helpdesk test browser');

    expect($result['id'])->toBe(42)
        ->and($result['ticket_number'])->toBe('TKT-20261117-0001')
        ->and($result['notifiable_user_ids'])->toBe([]);
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request['ip_address'] === '203.0.113.10'
        && $request['user_agent'] === 'Helpdesk test browser');
});

test('guest success receipt is read from the Go backend', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/tickets/TKT-20261117-0001/receipt' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
            'title' => 'Komputer tidak menyala.',
            'reporter_name' => 'Budi',
            'created_at' => '2026-11-17T09:00:00+07:00',
        ]),
    ]);

    $receipt = app(GoHelpdeskApi::class)->ticketSuccessReceipt('TKT-20261117-0001');

    expect($receipt)->toMatchArray([
        'ticket_number' => 'TKT-20261117-0001',
        'reporter_name' => 'Budi',
    ]);
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/tickets/TKT-20261117-0001/receipt');
});

test('admin ticket update conflicts return an actionable message', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'message' => 'Tiket sedang ditangani petugas lain.',
        ], 409),
    ]);

    $result = app(GoHelpdeskApi::class)->updateAdminTicket(
        ticketId: 42,
        update: ['status_id' => 1],
        actorId: 7,
        actorName: 'Budi',
        actorType: 'Superadmin',
        lockMinutes: 30,
    );

    expect($result)->toBe([
        'updated' => false,
        'message' => 'Tiket sedang ditangani petugas lain.',
    ]);
});

test('admin ticket update validation errors return to the Inertia form', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'errors' => ['status_id' => 'Perubahan status tersebut tidak valid.'],
        ], 422),
    ]);

    expect(fn () => app(GoHelpdeskApi::class)->updateAdminTicket(
        ticketId: 42,
        update: ['status_id' => 3],
        actorId: 7,
        actorName: 'Budi',
        actorType: 'IT Staff',
        lockMinutes: 30,
    ))->toThrow(ValidationException::class);
});

test('admin ticket form delegates changes to Go when migration is enabled', function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    $admin = User::factory()->create();
    $admin->assignRole('Superadmin');
    $category = Category::factory()->create(['is_active' => true]);
    $status = Status::where('system_key', 'open')->firstOrFail();
    $ticket = Ticket::factory()->create([
        'category_id' => $category->id,
        'status_id' => $status->id,
        'updated_by_name' => null,
    ]);

    config(['services.go_backend.api_key' => 'internal-test-key']);
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id => Http::response([
            'ticket_number' => $ticket->ticket_number,
        ]),
    ]);

    $response = $this->actingAs($admin)->put("/admin/tiket/{$ticket->id}", [
        'status_id' => $status->id,
        'priority_id' => null,
        'pic_id' => null,
        'note' => 'Pemeriksaan awal selesai.',
    ]);

    $response->assertRedirect(route('admin.tickets.show', $ticket));
    Http::assertSent(fn (Request $request) => $request->method() === 'PUT'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id
        && $request['actor_id'] === $admin->id
        && $request['actor_type'] === 'Superadmin');
    expect($ticket->fresh()->updated_by_name)->toBeNull();
});

test('superadmin lock takeover is delegated to Go when migration is enabled', function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    $admin = User::factory()->create();
    $admin->assignRole('Superadmin');
    $category = Category::factory()->create(['is_active' => true]);
    $pic = User::factory()->create();
    $status = Status::where('system_key', 'in_progress')->firstOrFail();
    $ticket = Ticket::factory()->create([
        'category_id' => $category->id,
        'status_id' => $status->id,
        'pic_id' => $pic->id,
        'locked_at' => now(),
        'lock_expires_at' => now()->addMinutes(20),
    ]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/take-over' => Http::response([
            'ticket_number' => $ticket->ticket_number,
        ]),
    ]);

    $response = $this->actingAs($admin)->post("/admin/tiket/{$ticket->id}/ambil-alih");

    $response->assertRedirect();
    $response->assertSessionHas('success');
    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/take-over'
        && $request['actor_id'] === $admin->id
        && $request['actor_type'] === 'Superadmin');
    expect($ticket->fresh()->lock_expires_at)->not->toBeNull();
});

test('admin ticket reopens are sent to the internal Go API', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->reopenAdminTicket(
        ticketId: 42,
        note: 'Masalah muncul kembali',
        actorId: 7,
        actorName: 'Budi',
        ipAddress: '203.0.113.10',
        userAgent: 'Helpdesk test browser',
    );

    expect($result)->toBe([
        'updated' => true,
        'ticket_number' => 'TKT-20261117-0001',
    ]);

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['actor_id'] === 7
        && $request['actor_type'] === 'Superadmin'
        && $request['note'] === 'Masalah muncul kembali'
        && $request['ip_address'] === '203.0.113.10'
        && $request['user_agent'] === 'Helpdesk test browser');
});

test('admin ticket reopen conflicts return an actionable message', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen' => Http::response([
            'message' => 'Hanya tiket yang sudah diselesaikan yang dapat dibuka kembali.',
        ], 409),
    ]);

    $result = app(GoHelpdeskApi::class)->reopenAdminTicket(
        ticketId: 42,
        note: '',
        actorId: 7,
        actorName: 'Budi',
    );

    expect($result)->toBe([
        'updated' => false,
        'message' => 'Hanya tiket yang sudah diselesaikan yang dapat dibuka kembali.',
    ]);
});

test('superadmin reopens are delegated to Go without mutating Laravel ticket state', function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    $admin = User::factory()->create(['name' => 'Budi Superadmin']);
    $admin->assignRole('Superadmin');
    $category = Category::factory()->create(['is_active' => true]);
    $resolved = Status::where('system_key', 'resolved')->firstOrFail();
    $ticket = Ticket::factory()->create([
        'category_id' => $category->id,
        'status_id' => $resolved->id,
        'resolved_at' => now(),
    ]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/reopen' => Http::response([
            'ticket_number' => $ticket->ticket_number,
        ]),
    ]);

    $this->actingAs($admin)
        ->post("/admin/tiket/{$ticket->id}/buka-kembali", [
            'note' => 'Pelapor menyatakan masalah muncul kembali.',
        ])
        ->assertRedirect()
        ->assertSessionHas('success');

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/reopen'
        && $request['actor_id'] === $admin->id
        && $request['actor_type'] === 'Superadmin'
        && $request['note'] === 'Pelapor menyatakan masalah muncul kembali.');
    expect($ticket->fresh()->status_id)->toBe($resolved->id)
        ->and($ticket->fresh()->resolved_at)->not->toBeNull();
});

test('admin ticket resolution is sent to Go with an optional multipart proof', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/resolve' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->resolveAdminTicket(
        ticketId: 42,
        resolution: [
            'resolution_notes' => 'Koneksi sudah normal.',
            'note' => 'Kabel LAN diganti.',
        ],
        proof: fakeProofImage('bukti.jpg'),
        actorId: 7,
        actorName: 'Andi',
        actorType: 'IT Staff',
        lockMinutes: 30,
        ipAddress: '203.0.113.10',
        userAgent: 'Helpdesk test browser',
    );

    expect($result)->toBe([
        'updated' => true,
        'ticket_number' => 'TKT-20261117-0001',
    ]);

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/resolve'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request->isMultipart()
        && ! isset($request['proof']));

    $body = Http::recorded()->last()[0]->body();
    expect($body)->toContain(
        'name="actor_id"',
        "\r\n\r\n7\r\n",
        'Koneksi sudah normal.',
        'Kabel LAN diganti.',
        '203.0.113.10',
        'Helpdesk test browser',
        'name="proof_photo"',
        'bukti.jpg',
    );
});

test('resolution delegates proof upload to Go without storing it in Laravel', function () {
    Storage::fake('local');
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    $staff = User::factory()->create(['name' => 'Andi IT Staff']);
    $staff->assignRole('IT Staff');
    $category = Category::factory()->create(['is_active' => true]);
    $open = Status::where('system_key', 'open')->firstOrFail();
    $ticket = Ticket::factory()->create([
        'category_id' => $category->id,
        'status_id' => $open->id,
        'pic_id' => null,
    ]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/resolve' => Http::response([
            'ticket_number' => $ticket->ticket_number,
        ]),
    ]);

    $this->withoutMiddleware([
        \App\Http\Middleware\CheckRole::class,
        \App\Http\Middleware\GoSessionContext::class,
        \App\Http\Middleware\RequireGoSession::class,
        \App\Http\Middleware\ShareUnreadCount::class,
    ])
        ->actingAs($staff)
        ->post("/admin/tiket/{$ticket->id}/selesaikan", [
            'proof_photo' => fakeProofImage('bukti-go.jpg'),
            'resolution_notes' => 'Koneksi berhasil dipulihkan.',
            'note' => 'Mengganti kabel LAN.',
        ])
        ->assertRedirect(route('admin.tickets.show', $ticket))
        ->assertSessionHas('success');

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/resolve'
        && $request->isMultipart()
        && str_contains($request->body(), 'Koneksi berhasil dipulihkan.')
        && ! isset($request['proof']));

    expect(Storage::disk('local')->allFiles())->toBeEmpty();
    expect($ticket->fresh()->status_id)->toBe($open->id)
        ->and(TicketAttachment::where('ticket_id', $ticket->id)->exists())->toBeFalse();
});

test('failed Go ticket resolution removes the staged proof and leaves ticket unchanged', function () {
    Storage::fake('local');
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    $staff = User::factory()->create(['name' => 'Andi IT Staff']);
    $staff->assignRole('IT Staff');
    $category = Category::factory()->create(['is_active' => true]);
    $open = Status::where('system_key', 'open')->firstOrFail();
    $ticket = Ticket::factory()->create([
        'category_id' => $category->id,
        'status_id' => $open->id,
        'pic_id' => null,
    ]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/resolve' => Http::response([
            'message' => 'Tiket sedang ditangani petugas lain.',
        ], 409),
    ]);

    $this->withoutMiddleware([
        \App\Http\Middleware\CheckRole::class,
        \App\Http\Middleware\GoSessionContext::class,
        \App\Http\Middleware\RequireGoSession::class,
        \App\Http\Middleware\ShareUnreadCount::class,
    ])
        ->actingAs($staff)
        ->post("/admin/tiket/{$ticket->id}/selesaikan", [
            'proof_photo' => fakeProofImage('bukti-gagal-go.jpg'),
        ])
        ->assertRedirect()
        ->assertSessionHas('error', 'Tiket sedang ditangani petugas lain.');

    expect(Storage::disk('local')->allFiles())->toBe([])
        ->and($ticket->fresh()->status_id)->toBe($open->id)
        ->and(TicketAttachment::where('ticket_id', $ticket->id)->exists())->toBeFalse();
});

test('Go validates uploaded proof when Go-backed resolution is enabled', function () {
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    $staff = User::factory()->create(['name' => 'Andi IT Staff']);
    $staff->assignRole('IT Staff');
    $category = Category::factory()->create(['is_active' => true]);
    $open = Status::where('system_key', 'open')->firstOrFail();
    $ticket = Ticket::factory()->create([
        'category_id' => $category->id,
        'status_id' => $open->id,
        'pic_id' => null,
    ]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/resolve' => Http::response([
            'errors' => ['proof_photo' => 'Bukti harus berupa gambar.'],
        ], 422),
    ]);

    $this->withoutMiddleware([
        \App\Http\Middleware\CheckRole::class,
        \App\Http\Middleware\GoSessionContext::class,
        \App\Http\Middleware\RequireGoSession::class,
        \App\Http\Middleware\ShareUnreadCount::class,
    ])
        ->actingAs($staff)
        ->from("/admin/tiket/{$ticket->id}")
        ->post("/admin/tiket/{$ticket->id}/selesaikan", [
            'proof_photo' => UploadedFile::fake()->createWithContent('invalid.png', 'not an image'),
        ])
        ->assertRedirect("/admin/tiket/{$ticket->id}")
        ->assertSessionHasErrors('proof_photo');

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/'.$ticket->id.'/resolve'
        && $request->isMultipart()
        && str_contains($request->body(), 'invalid.png')
        && str_contains($request->body(), 'not an image'));
});

test('resolution proof is streamed through Go using the authenticated session', function () {
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    $staff = User::factory()->create(['name' => 'Andi IT Staff']);
    $staff->assignRole('IT Staff');
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/attachments/9' => Http::response(
            'proof image bytes',
            200,
            [
                'Content-Type' => 'image/png',
                'Content-Disposition' => 'inline; filename="proof.png"',
            ],
        ),
    ]);

    $this->withoutMiddleware([
        \App\Http\Middleware\CheckRole::class,
        \App\Http\Middleware\GoSessionContext::class,
        \App\Http\Middleware\RequireGoSession::class,
        \App\Http\Middleware\ShareUnreadCount::class,
    ])
        ->actingAs($staff)
        ->get('/admin/tiket/42/bukti/9')
        ->assertOk()
        ->assertContent('proof image bytes')
        ->assertHeader('Content-Type', 'image/png')
        ->assertHeader('Cache-Control', 'no-store, private')
        ->assertHeader('X-Content-Type-Options', 'nosniff');

    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/attachments/9'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('Go proof adapter forwards the browser session cookie and internal API key', function () {
    $sessionCookie = str_repeat('a', 43);
    request()->cookies->set('helpdesk_session', $sessionCookie);
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/attachments/9' => Http::response('proof bytes'),
    ]);

    $response = app(GoHelpdeskApi::class)->adminTicketProof(42, 9);

    expect($response->body())->toBe('proof bytes');
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/attachments/9'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request->hasHeader('Cookie', 'helpdesk_session='.$sessionCookie));
});

test('admin ticket deletion is delegated to Go without exposing attachment paths', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $result = app(GoHelpdeskApi::class)->deleteAdminTicket(
        ticketId: 42,
        actorId: 7,
        actorName: 'Budi',
        ipAddress: '203.0.113.10',
        userAgent: 'Helpdesk test browser',
    );

    expect($result)->toBe([
        'deleted' => true,
        'ticket_number' => 'TKT-20261117-0001',
    ]);

    Http::assertSent(fn (Request $request) => $request->method() === 'DELETE'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request['actor_id'] === 7
        && $request['actor_type'] === 'Superadmin'
        && $request['ip_address'] === '203.0.113.10'
        && $request['user_agent'] === 'Helpdesk test browser');
});
