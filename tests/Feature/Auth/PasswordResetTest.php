<?php

use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Http;
use Laravel\Fortify\Features;

beforeEach(function () {
    $this->skipUnlessFortifyHas(Features::resetPasswords());
    config([
        'services.go_backend.url' => 'http://127.0.0.1:6060',
        'services.go_backend.api_key' => 'internal-test-key',
    ]);
});

test('reset password link screen can be rendered', function () {
    $response = $this->get(route('password.request'));

    $response->assertOk();
});

test('reset password link can be requested', function () {
    Http::fake([
        '*/api/v1/auth/password-reset/request' => Http::response([
            'status' => 'sent',
        ]),
    ]);

    $email = 'admin@example.test';
    $this->post(route('password.email'), ['email' => $email])
        ->assertRedirect()
        ->assertSessionHas('status', __('passwords.sent'));

    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && parse_url($request->url(), PHP_URL_PATH) === '/api/v1/auth/password-reset/request'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request->data() === ['email' => $email]);
});

test('reset password screen can be rendered', function () {
    $this->get(route('password.reset', [
        'token' => str_repeat('a', 43),
        'email' => 'admin@example.test',
    ]))
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('auth/reset-password')
            ->where('token', str_repeat('a', 43))
            ->where('email', 'admin@example.test'));
});

test('password can be reset with valid token', function () {
    Http::fake([
        '*/api/v1/auth/password-reset/reset' => Http::response(['status' => 'reset']),
    ]);

    $response = $this->post(route('password.update'), [
        'token' => str_repeat('a', 43),
        'email' => 'admin@example.test',
        'password' => 'new-password',
        'password_confirmation' => 'new-password',
    ]);

    $response->assertSessionHasNoErrors()
        ->assertRedirect(route('login'))
        ->assertSessionHas('status', __('passwords.reset'));
    Http::assertSent(fn (ClientRequest $request) => $request->method() === 'POST'
        && parse_url($request->url(), PHP_URL_PATH) === '/api/v1/auth/password-reset/reset'
        && $request->hasHeader('Authorization', 'Bearer internal-test-key')
        && $request->data() === [
            'email' => 'admin@example.test',
            'token' => str_repeat('a', 43),
            'password' => 'new-password',
            'password_confirmation' => 'new-password',
        ]);
});

test('password cannot be reset with invalid token', function () {
    Http::fake([
        '*/api/v1/auth/password-reset/reset' => Http::response([
            'errors' => ['email' => 'Tautan reset password tidak valid atau sudah kedaluwarsa.'],
        ], 422),
    ]);

    $response = $this->post(route('password.update'), [
        'token' => str_repeat('b', 43),
        'email' => 'admin@example.test',
        'password' => 'newpassword123',
        'password_confirmation' => 'newpassword123',
    ]);

    $response->assertSessionHasErrors('email');
});

test('unknown email receives the same response without exposing account existence', function () {
    Http::fake([
        '*/api/v1/auth/password-reset/request' => Http::response(['status' => 'sent']),
    ]);

    $this->post(route('password.email'), ['email' => 'unknown@example.test'])
        ->assertRedirect()
        ->assertSessionHas('status', __('passwords.sent'));
});
