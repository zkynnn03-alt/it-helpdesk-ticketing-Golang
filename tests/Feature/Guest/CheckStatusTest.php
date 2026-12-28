<?php

use App\Models\Category;
use App\Models\Status;
use App\Models\Ticket;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

beforeEach(function () {
    $category = Category::factory()->create(['name' => 'NETWORK', 'is_active' => true]);
    $openStatus = Status::where('name', Status::NAME_OPEN)->firstOrFail();

    Ticket::factory()->create([
        'ticket_number' => 'TKT-20261014-0001',
        'reporter_name' => 'Siti Nurhaliza',
        'reporter_department' => 'HRD',
        'title' => 'Wi-Fi lantai 2 tidak terhubung',
        'description' => 'Tidak bisa konek ke Wi-Fi kantor sejak jam 9 pagi.',
        'category_id' => $category->id,
        'status_id' => $openStatus->id,
        'created_by_name' => 'Siti Nurhaliza',
        'created_by_type' => 'Guest',
    ]);

    Http::fake([
        'http://127.0.0.1:6060/api/v1/tickets*' => function (Request $request) {
            $path = parse_url($request->url(), PHP_URL_PATH);
            if ($path === '/api/v1/tickets') {
                parse_str(parse_url($request->url(), PHP_URL_QUERY) ?? '', $query);
                if (($query['reporter_name'] ?? '') !== 'Siti') {
                    return Http::response([
                        'data' => [],
                        'links' => [],
                        'total' => 0,
                        'from' => null,
                        'to' => null,
                    ]);
                }

                return Http::response([
                    'data' => [[
                        'id' => 1,
                        'ticket_number' => 'TKT-20261014-0001',
                        'title' => 'Wi-Fi lantai 2 tidak terhubung',
                        'created_at' => '2026-10-14T09:00:00+07:00',
                        'status' => [
                            'name' => Status::NAME_OPEN,
                            'color_token' => 'blue',
                        ],
                    ]],
                    'links' => [],
                    'total' => 1,
                    'from' => 1,
                    'to' => 1,
                ]);
            }

            $ticketNumber = basename($path);
            if (strtoupper($ticketNumber) !== 'TKT-20261014-0001') {
                return Http::response(['error' => 'ticket_not_found'], 404);
            }

            return Http::response([
                'ticket_number' => 'TKT-20261014-0001',
                'title' => 'Wi-Fi lantai 2 tidak terhubung',
                'category' => 'NETWORK',
                'status' => [
                    'name' => Status::NAME_OPEN,
                    'system_key' => Status::KEY_OPEN,
                    'color_token' => 'blue',
                    'color_hex' => '#2563EB',
                ],
                'created_at' => '2026-10-14T09:00:00+07:00',
                'resolved_at' => null,
            ]);
        },
    ]);
});

test('halaman cek status dapat diakses oleh guest', function () {
    $response = $this->get('/cek-status');

    $response->assertOk();
});

test('guest dapat mencari tiket menggunakan nomor tiket yang valid', function () {
    $response = $this->post('/cek-status', [
        'search_type' => 'ticket_number',
        'search_term' => 'TKT-20261014-0001',
    ]);

    $response->assertRedirect(route('guest.tickets.status', ['ticket_number' => 'TKT-20261014-0001']));
    Http::assertSent(fn (Request $request) => str_contains($request->url(), '/api/v1/tickets/TKT-20261014-0001'));
});

test('pencarian nomor tiket bersifat case-insensitive', function () {
    $response = $this->post('/cek-status', [
        'search_type' => 'ticket_number',
        'search_term' => 'tkt-20261014-0001',
    ]);

    $response->assertRedirect(route('guest.tickets.status', ['ticket_number' => 'TKT-20261014-0001']));
});

test('pencarian nomor tiket yang tidak terdaftar mengembalikan pesan error', function () {
    $response = $this->from('/cek-status')->post('/cek-status', [
        'search_type' => 'ticket_number',
        'search_term' => 'TKT-99999999-9999',
    ]);

    $response->assertRedirect('/cek-status');
    $response->assertSessionHasErrors('search_term');
});

test('guest dapat mencari tiket berdasarkan nama pelapor di halaman cek status', function () {
    $this->post('/cek-status', [
        'search_type' => 'reporter_name',
        'search_term' => 'Siti',
    ])->assertRedirect('/cek-status?search_type=reporter_name&search_term=Siti');

    $this->get('/cek-status?search_type=reporter_name&search_term=Siti')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('guest/check-status')
            ->where('search.type', 'reporter_name')
            ->where('search.term', 'Siti')
            ->where('tickets.total', 1)
            ->where('tickets.data.0.ticket_number', 'TKT-20261014-0001')
        );

    Http::assertSent(fn (Request $request) => parse_url($request->url(), PHP_URL_PATH) === '/api/v1/tickets'
        && str_contains($request->url(), 'reporter_name=Siti'));
});

test('pencarian berdasarkan nama tidak mengembalikan tiket tanpa hasil', function () {
    $this->get('/cek-status?search_type=reporter_name&search_term=Tidak+Ada')
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('tickets.total', 0)
            ->where('tickets.data', [])
        );
});

test('url tiket saya lama mengarah ke halaman cek status gabungan', function () {
    $this->get('/tiket-saya?reporter_name=Siti')
        ->assertRedirect('/cek-status?search_type=reporter_name&search_term=Siti');
});

test('halaman detail tiket guest menampilkan informasi yang aman', function () {
    $response = $this->get('/status/TKT-20261014-0001');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('guest/ticket-status')
        ->has('ticket.ticket_number')
        ->has('ticket.status')
        ->has('ticket.title')
        ->missing('ticket.description')
        ->missing('ticket.reporter_name')
        ->missing('ticket.reporter_department')
        ->missing('ticket.resolution_notes')
        ->where('ticket.ticket_number', 'TKT-20261014-0001')
    );

    Http::assertSent(fn (Request $request) => str_contains($request->url(), '/api/v1/tickets/TKT-20261014-0001')
        && $request->method() === 'GET');
});
