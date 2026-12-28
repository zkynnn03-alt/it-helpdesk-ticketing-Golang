<?php

namespace App\Http\Middleware;

use App\Services\GoHelpdeskApi;
use Closure;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Symfony\Component\HttpFoundation\Response;

class ShareUnreadCount
{
    public function __construct(private readonly GoHelpdeskApi $goApi) {}

    public function handle(Request $request, Closure $next): Response
    {
        if ($request->user()?->hasApplicationPermission('view notifications')) {
            Inertia::share('unread_count', $this->goApi->unreadAdminNotificationCount((int) $request->user()->id));
        } else {
            Inertia::share('unread_count', 0);
        }

        return $next($request);
    }
}
