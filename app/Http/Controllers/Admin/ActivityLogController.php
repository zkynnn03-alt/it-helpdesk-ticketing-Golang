<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class ActivityLogController extends Controller
{
    public function index(Request $request, GoHelpdeskApi $goApi): Response
    {
        $validated = $request->validate([
            'keyword' => ['nullable', 'string', 'max:100'],
            'user_id' => ['nullable', 'integer', 'min:1'],
            'action' => ['nullable', 'string', 'max:100'],
            'date_from' => ['nullable', 'date_format:Y-m-d'],
            'date_to' => ['nullable', 'date_format:Y-m-d'],
            'page' => ['nullable', 'integer', 'min:1', 'max:1000000'],
        ]);
        $filters = array_filter(
            array_intersect_key($validated, array_flip(['keyword', 'user_id', 'action', 'date_from', 'date_to'])),
            static fn (mixed $value): bool => $value !== null && $value !== '',
        );
        $logs = $goApi->adminActivityLogs(
            array_map(static fn (mixed $value): string => (string) $value, $filters),
            (int) ($validated['page'] ?? 1),
        );

        return Inertia::render('admin/activity-logs/index', [
            'logs' => $logs['logs'],
            'filters' => $filters,
            'users' => $logs['users'],
            'actions' => $logs['actions'],
        ]);
    }
}
