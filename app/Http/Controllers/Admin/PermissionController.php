<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class PermissionController extends Controller
{
    public function index(Request $request, GoHelpdeskApi $goApi): Response
    {
        $page = $request->query('page', 1);
        $page = is_numeric($page) ? max(1, min((int) $page, 1_000_000)) : 1;
        $permissions = $goApi->adminPermissions($page);

        return Inertia::render('admin/permissions/index', [
            'permissions' => $permissions,
        ]);
    }
}
