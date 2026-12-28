<?php

use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

beforeEach(function () {
    $this->user = User::factory()->create([
        'name' => 'Habibi Pegawai',
    ]);
});

test('endpoint autentikasi broadcasting terdaftar', function () {
    $route = Route::getRoutes()->match(Request::create('/broadcasting/auth', 'POST'));

    expect($route->uri())->toBe('broadcasting/auth');
    expect($route->getActionName())->toContain('BroadcastController@authenticate');
});

test('tamu tidak dapat mengautentikasi channel privat', function () {
    $response = $this->postJson('/broadcasting/auth', [
        'channel_name' => 'private-notifications.1',
        'socket_id' => '123.456',
    ]);

    $response->assertForbidden();
});

test('pengguna dapat mengautentikasi channel notifikasinya sendiri', function () {
    $response = $this->actingAs($this->user)->postJson('/broadcasting/auth', [
        'channel_name' => 'private-notifications.'.$this->user->id,
        'socket_id' => '123.456',
    ]);

    $response->assertOk();
    $response->assertJsonStructure(['auth']);
});

test('pengguna tidak dapat mengautentikasi channel notifikasi pengguna lain', function () {
    $other = User::factory()->create(['name' => 'Pengguna Lain']);

    $response = $this->actingAs($this->user)->postJson('/broadcasting/auth', [
        'channel_name' => 'private-notifications.'.$other->id,
        'socket_id' => '123.456',
    ]);

    $response->assertForbidden();
});
