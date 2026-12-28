<?php

namespace App\Http\Controllers\Auth;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class GoPasswordResetController extends Controller
{
    public function requestLink(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $email = $request->input('email');
        $goApi->requestPasswordReset(is_string($email) ? $email : '');

        return back()->with('status', __('passwords.sent'));
    }

    public function reset(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $fields = [];
        foreach (['email', 'token', 'password', 'password_confirmation'] as $field) {
            $value = $request->input($field);
            $fields[$field] = is_string($value) ? $value : '';
        }

        $goApi->resetPassword($fields);

        return redirect()->route('login')->with('status', __('passwords.reset'));
    }
}
