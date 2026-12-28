<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Spatie\Permission\Exceptions\PermissionDoesNotExist;
use Symfony\Component\HttpFoundation\Response;

class CheckPermission
{
    public function handle(Request $request, Closure $next, string $permission): Response
    {
        $user = $request->user();

        if (! $user) {
            abort(403, 'Anda tidak memiliki izin yang diperlukan untuk mengakses halaman ini.');
        }

        try {
            $hasPermission = $user->hasApplicationPermission($permission);
        } catch (PermissionDoesNotExist $e) {
            $hasPermission = false;
        }

        if (! $hasPermission) {
            abort(403, 'Anda tidak memiliki izin yang diperlukan untuk mengakses halaman ini.');
        }

        return $next($request);
    }
}
