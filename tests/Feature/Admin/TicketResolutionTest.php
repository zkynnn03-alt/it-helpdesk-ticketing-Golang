<?php

use App\Models\User;
use Illuminate\Http\Client\Request;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Http;
use Spatie\Permission\Models\Role;

beforeEach(function () {
    Role::firstOrCreate(['name' => 'Superadmin', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'IT Staff', 'guard_name' => 'web']);
    Role::firstOrCreate(['name' => 'Pemantau', 'guard_name' => 'web']);

    $this->admin = User::factory()->create(['name' => 'Budi Superadmin']);
    $this->admin->assignRole('Superadmin');

    $this->staff = User::factory()->create(['name' => 'Andi IT Staff']);
    $this->staff->assignRole('IT Staff');

    $this->observer = User::factory()->create(['name' => 'Dewi Pemantau']);
    $this->observer->assignRole('Pemantau');
});

test('tiket dapat diselesaikan dengan atau tanpa bukti foto melalui Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/resolve' => Http::response([
            'ticket_number' => 'TKT-20261117-0001',
        ]),
    ]);

    $this->actingAs($this->staff)
        ->post('/admin/tiket/42/selesaikan', [
            'proof_photo' => fakeProofImage('bukti-perbaikan.jpg'),
        ])
        ->assertRedirect(route('admin.tickets.show', 42))
        ->assertSessionHas('success', 'Tiket TKT-20261117-0001 berhasil diselesaikan.');

    $this->actingAs($this->staff)
        ->post('/admin/tiket/42/selesaikan', [
            'resolution_notes' => 'Sudah diperbaiki tanpa dokumentasi.',
        ])
        ->assertRedirect(route('admin.tickets.show', 42))
        ->assertSessionHas('success');
});

test('error validasi bukti foto dan konflik dari Go dipetakan ke form', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/resolve' => Http::sequence()
            ->push(['errors' => ['proof_photo' => 'Format bukti foto harus JPG, JPEG, PNG, atau WebP.']], 422)
            ->push(['message' => 'Tiket ini sudah diselesaikan atau statusnya tidak dapat diselesaikan.'], 409),
    ]);

    $this->actingAs($this->staff)
        ->from('/admin/tiket/42')
        ->post('/admin/tiket/42/selesaikan', [
            'proof_photo' => UploadedFile::fake()->create('dokumen.pdf', 120, 'application/pdf'),
        ])
        ->assertSessionHasErrors('proof_photo');

    $this->actingAs($this->admin)
        ->post('/admin/tiket/42/selesaikan', [
            'proof_photo' => fakeProofImage('bukti-kedua.jpg'),
        ])
        ->assertSessionHas('error', 'Tiket ini sudah diselesaikan atau statusnya tidak dapat diselesaikan.');
});

test('bukti foto hanya dapat diakses petugas berwenang dan 404 dari Go dipertahankan', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/attachments/9' => Http::response(
            'proof-bytes',
            200,
            ['Content-Type' => 'image/jpeg', 'Content-Disposition' => 'inline; filename="bukti.jpg"'],
        ),
        'http://127.0.0.1:6060/api/v1/admin/tickets/99/attachments/9' => Http::response(
            ['error' => 'ticket_proof_not_found'],
            404,
        ),
    ]);

    $url = route('admin.tickets.proof', [42, 9]);

    $this->get($url)->assertRedirect('/login');
    $this->actingAs($this->observer)->get($url)->assertForbidden();
    $this->actingAs($this->staff)->get($url)->assertOk()->assertContent('proof-bytes');
    $this->actingAs($this->staff)->get(route('admin.tickets.proof', [99, 9]))->assertNotFound();
});

test('hanya superadmin yang dapat membuka kembali tiket resolved melalui Go', function () {
    Http::fake([
        'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen' => Http::sequence()
            ->push(['ticket_number' => 'TKT-20261117-0001'])
            ->push(['message' => 'Hanya tiket yang sudah diselesaikan yang dapat dibuka kembali.'], 409),
    ]);

    $this->actingAs($this->staff)
        ->post('/admin/tiket/42/buka-kembali')
        ->assertForbidden();

    $this->actingAs($this->admin)
        ->post('/admin/tiket/42/buka-kembali', [
            'note' => 'Pelapor menyatakan masalah muncul kembali.',
        ])
        ->assertSessionHas('success');

    Http::assertSent(fn (Request $request) => $request->method() === 'POST'
        && $request->url() === 'http://127.0.0.1:6060/api/v1/admin/tickets/42/reopen'
        && $request['actor_id'] === $this->admin->id
        && $request['note'] === 'Pelapor menyatakan masalah muncul kembali.');

    $this->actingAs($this->admin)
        ->post('/admin/tiket/42/buka-kembali')
        ->assertSessionHas('error');
});
