<?php

use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

beforeEach(function () {
    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
});

test('superadmin dapat mengakses laporan dari backend Go dan memfilter periode (AC-16)', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/reports*' => Http::response([
            'dateFrom' => '2026-11-02',
            'dateTo' => '2026-11-18',
            'totalTickets' => 3,
            'byCategory' => [['name' => 'NETWORK', 'count' => 2]],
            'byStatus' => [['name' => 'Open', 'count' => 3, 'color_token' => 'blue', 'color_hex' => '#2563EB']],
            'byPriority' => [['name' => 'High', 'count' => 1, 'color_token' => 'orange', 'color_hex' => '#EA580C']],
            'tickets' => [['id' => 1, 'ticket_number' => 'TKT-20261118-0001']],
        ]),
    ]);

    $response = $this->actingAs($this->admin)
        ->get('/admin/laporan?date_from=2026-11-02&date_to=2026-11-18');

    $response->assertOk();
    $response->assertInertia(fn ($page) => $page
        ->component('admin/report')
        ->where('dateFrom', '2026-11-02')
        ->where('dateTo', '2026-11-18')
        ->where('totalTickets', 3)
        ->where('byCategory.0.name', 'NETWORK')
        ->has('byStatus', 1)
        ->has('byPriority', 1)
        ->has('tickets', 1)
    );
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/reports?')
        && str_contains($request->url(), 'date_from=2026-11-02')
        && str_contains($request->url(), 'date_to=2026-11-18')
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('ekspor laporan memakai CSV UTF-8 dari backend Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/reports/export*' => Http::response(
            "\xEF\xBB\xBFREKAPITULASI LAYANAN IT HELPDESK\nTKT-20261118-0001",
            200,
            ['Content-Type' => 'text/csv; charset=UTF-8'],
        ),
    ]);

    $response = $this->actingAs($this->admin)
        ->get('/admin/laporan/export?date_from=2026-11-01&date_to=2026-11-18');

    $response->assertOk()
        ->assertHeader('content-type', 'text/csv; charset=UTF-8')
        ->assertHeader('content-disposition', 'attachment; filename="laporan-helpdesk-2026-11-01-sd-2026-11-18.csv"');
    expect($response->getContent())->toStartWith("\xEF\xBB\xBF")
        ->toContain('TKT-20261118-0001');
    Http::assertSent(fn (Request $request) => $request->method() === 'GET'
        && str_starts_with($request->url(), 'http://127.0.0.1:6060/api/v1/admin/reports/export?')
        && str_contains($request->url(), 'date_from=2026-11-01')
        && str_contains($request->url(), 'date_to=2026-11-18')
        && str_contains($request->url(), 'printed_at=')
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('tamu tidak dapat mengakses halaman laporan', function () {
    $this->get('/admin/laporan')->assertRedirect('/login');
});
