<?php

namespace App\Http\Controllers\Auth;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;

class GoSessionController extends Controller
{
    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $request->merge(['remember' => $request->boolean('remember')]);
        $validated = $request->validate([
            'email' => ['required', 'email', 'max:255'],
            'password' => ['required', 'string'],
            'remember' => ['nullable', 'boolean'],
        ]);
        $result = $goApi->login(
            $validated['email'],
            $validated['password'],
            (bool) ($validated['remember'] ?? false),
        );

        $request->session()->regenerate();

        return redirect()->intended('/admin/dashboard')
            ->with('success', 'Berhasil masuk ke portal admin.')
            ->header('Set-Cookie', $result['set_cookie']);
    }

    public function destroy(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $cookie = $request->cookie('helpdesk_session');
        $csrfToken = $request->attributes->get('go_csrf_token');
        if (is_string($cookie) && $cookie !== '' && is_string($csrfToken) && $csrfToken !== '') {
            $goApi->logout($cookie, $csrfToken);
        }

        Auth::guard('web')->logout();
        $request->session()->invalidate();
        $request->session()->regenerateToken();

        return redirect('/login')
            ->with('success', 'Anda telah keluar dari sesi admin.')
            ->header(
                'Set-Cookie',
                'helpdesk_session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax',
            );
    }
}
