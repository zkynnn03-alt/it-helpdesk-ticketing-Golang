<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response as InertiaResponse;
use Symfony\Component\HttpFoundation\Response as HttpResponse;

class NotificationController extends Controller
{
    public function index(Request $request, GoHelpdeskApi $goApi): InertiaResponse|JsonResponse
    {
        $validated = $request->validate([
            'page' => ['nullable', 'integer', 'min:1', 'max:1000000'],
        ]);
        $result = $goApi->adminNotifications((int) $request->user()->id, (int) ($validated['page'] ?? 1));

        if ($request->expectsJson()) {
            return response()->json($result);
        }

        return Inertia::render('admin/notifications', [
            'notifications' => $result['notifications'],
            'unread_count' => $result['unread_count'],
        ]);
    }

    public function markAsRead(Request $request, string $id, GoHelpdeskApi $goApi): HttpResponse
    {
        $goApi->markAdminNotificationAsRead((int) $request->user()->id, $id);

        return response()->noContent();
    }

    public function markAllAsRead(Request $request, GoHelpdeskApi $goApi): HttpResponse
    {
        $goApi->markAllAdminNotificationsAsRead((int) $request->user()->id);

        return response()->noContent();
    }
}
