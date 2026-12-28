<?php

use App\Models\User;
use App\Support\AppearanceColors;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

beforeEach(function () {
    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
});

test('master data categories, priorities, statuses, and departments are read from Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/*' => Http::response(['data' => []]),
    ]);

    $this->actingAs($this->admin);
    $pages = [
        ['/admin/master/kategori', 'admin/master/categories', 'categories'],
        ['/admin/master/prioritas', 'admin/master/priorities', 'priorities'],
        ['/admin/master/status', 'admin/master/statuses', 'statuses'],
        ['/admin/master/departemen', 'admin/master/departments', 'departments'],
    ];
    foreach ($pages as [$url, $component, $prop]) {
        $this->get($url)->assertOk()->assertInertia(fn ($page) => $page
            ->component($component)
            ->has($prop, 0)
        );
    }

    foreach (['categories', 'priorities', 'statuses', 'departments'] as $resource) {
        Http::assertSent(fn (Request $request) => $request->method() === 'GET'
            && str_ends_with($request->url(), '/api/v1/admin/master/'.$resource)
            && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
    }
});

test('create operations for all master data are sent to Go without Laravel DB queries', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/*' => Http::response(['id' => 999], 201),
    ]);

    $this->actingAs($this->admin)
        ->post('/admin/master/kategori', ['name' => 'GO MIGRATION CATEGORY', 'description' => 'Category'])
        ->assertSessionHas('success');
    $this->post('/admin/master/prioritas', ['name' => 'Go Urgent', 'level' => 9, 'color_hex' => '#0ea5e9'])
        ->assertSessionHas('success');
    $this->post('/admin/master/status', ['name' => 'Vendor Review', 'order' => 90, 'color_hex' => '#abcdef'])
        ->assertSessionHas('success');
    $this->post('/admin/master/departemen', ['name' => 'Go Migration Dept', 'code' => 'GO-MIG', 'description' => 'Department'])
        ->assertSessionHas('success');

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && str_ends_with($request->url(), '/api/v1/admin/master/statuses')
        && $request['color_token'] === 'neutral'
        && $request['color_hex'] === '#ABCDEF'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
});

test('master data updates and safe deletion are delegated to Go by ID without model binding', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/categories/15' => Http::response(null, 204),
        'http://127.0.0.1:6060/api/v1/admin/master/statuses/1' => Http::response([
            'error' => 'master_data_in_use',
            'name' => 'Open',
            'ticket_count' => 3,
        ], 409),
        'http://127.0.0.1:6060/api/v1/admin/master/priorities/8' => Http::response([
            'deleted' => true,
            'name' => 'Unused',
        ]),
    ]);

    $this->actingAs($this->admin)
        ->put('/admin/master/kategori/15', [
            'name' => 'RENAMED CATEGORY',
            'description' => 'Updated description',
            'is_active' => true,
        ])
        ->assertSessionHas('success');

    $this->from('/admin/master/status')
        ->delete('/admin/master/status/1')
        ->assertSessionHas('error', "Status 'Open' tidak dapat dihapus karena sudah digunakan oleh tiket yang ada.");

    $this->from('/admin/master/prioritas')
        ->delete('/admin/master/prioritas/8')
        ->assertSessionHas('success', "Prioritas 'Unused' berhasil dihapus.");

    Http::assertSent(fn (Request $request) => $request->method() === 'PUT'
        && str_ends_with($request->url(), '/api/v1/admin/master/categories/15')
        && $request['name'] === 'RENAMED CATEGORY'
        && $request['is_active'] === true
        && $request['actor_id'] === $this->admin->id
        && $request->hasHeader('Authorization', 'Bearer internal-test-key'));
    Http::assertSent(fn (Request $request) => $request->method() === 'DELETE'
        && str_ends_with($request->url(), '/api/v1/admin/master/statuses/1')
        && $request['actor_id'] === $this->admin->id);
    Http::assertSent(fn (Request $request) => $request->method() === 'DELETE'
        && str_ends_with($request->url(), '/api/v1/admin/master/priorities/8')
        && $request['actor_id'] === $this->admin->id);
});

test('warna hex status yang tidak valid ditolak', function () {
    $response = $this->actingAs($this->admin)->post('/admin/master/status', [
        'name' => 'Menunggu Vendor',
        'order' => 5,
        'color_hex' => '#GGGGGG',
    ]);

    $response->assertSessionHasErrors('color_hex');
});

test('validasi duplikat status dan prioritas dari Go dipetakan ke form', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/statuses' => Http::response([
            'errors' => ['order' => 'Urutan status sudah digunakan.'],
        ], 422),
        'http://127.0.0.1:6060/api/v1/admin/master/priorities' => Http::response([
            'errors' => ['level' => 'Level prioritas sudah digunakan.'],
        ], 422),
    ]);

    $this->actingAs($this->admin)
        ->post('/admin/master/status', ['name' => 'Custom', 'order' => 1, 'color_hex' => '#123456'])
        ->assertSessionHasErrors(['order' => 'Urutan status sudah digunakan.']);

    $this->actingAs($this->admin)
        ->post('/admin/master/prioritas', ['name' => 'Urgent', 'level' => 1, 'color_hex' => '#0EA5E9'])
        ->assertSessionHasErrors(['level' => 'Level prioritas sudah digunakan.']);
});

test('appearance colors cache is invalidated on priority and status changes and refreshed from Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/master/statuses/1' => Http::response(null, 204),
        'http://127.0.0.1:6060/api/v1/appearance/colors' => Http::response([
            'status' => ['Terbuka' => '#123456'],
            'priority' => ['Urgent' => '#0EA5E9'],
            'status_by_id' => [1 => '#123456'],
            'priority_by_id' => [5 => '#0EA5E9'],
        ]),
    ]);

    $this->actingAs($this->admin)
        ->put('/admin/master/status/1', [
            'name' => 'Terbuka',
            'order' => 9,
            'color_hex' => '#123456',
            'is_active' => false,
        ])
        ->assertSessionHas('success');

    expect(AppearanceColors::all()['status']['Terbuka'])->toBe('#123456')
        ->and(AppearanceColors::all()['priority']['Urgent'])->toBe('#0EA5E9');
});
