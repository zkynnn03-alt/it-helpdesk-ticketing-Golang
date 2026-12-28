<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class RoleController extends Controller
{
    public function index(Request $request, GoHelpdeskApi $goApi): Response
    {
        $keyword = $request->query('keyword');
        $filters = is_string($keyword) ? ['keyword' => $keyword] : [];
        $page = $request->query('page', 1);
        $page = is_numeric($page) ? max(1, min((int) $page, 1_000_000)) : 1;

        return Inertia::render('admin/roles/index', [
            'roles' => $goApi->adminRoles($filters, $page),
            'filters' => $filters,
            'permissions' => $goApi->adminRolePermissionOptions(),
        ]);
    }

    public function create(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/roles/create', [
            'permissions' => $goApi->adminRolePermissionOptions(),
        ]);
    }

    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $role = $goApi->createAdminRole($request->all());

        return redirect()->route('admin.roles.index')
            ->with('success', "Role {$role['name']} berhasil ditambahkan.");
    }

    public function edit(int $role, GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/roles/edit', [
            'role' => $goApi->adminRole($role),
            'permissions' => $goApi->adminRolePermissionOptions(),
        ]);
    }

    public function update(Request $request, int $role, GoHelpdeskApi $goApi): RedirectResponse
    {
        $roleData = $goApi->updateAdminRole($role, $request->all());

        return redirect()->route('admin.roles.index')
            ->with('success', "Role {$roleData['name']} berhasil diperbarui.");
    }

    public function destroy(int $role, GoHelpdeskApi $goApi): RedirectResponse
    {
        $result = $goApi->deleteAdminRole($role);
        if (! $result['deleted']) {
            return redirect()->route('admin.roles.index')
                ->with('error', 'Role Superadmin tidak dapat dihapus.');
        }

        return redirect()->route('admin.roles.index')
            ->with('success', "Role {$result['name']} berhasil dihapus.");
    }
}
