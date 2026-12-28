<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class UserController extends Controller
{
    public function index(Request $request, GoHelpdeskApi $goApi): Response
    {
        $filters = [];
        foreach (['keyword', 'role'] as $filter) {
            $value = $request->query($filter);
            if (is_string($value)) {
                $filters[$filter] = $value;
            }
        }
        $page = $request->query('page', 1);
        $page = is_numeric($page) ? max(1, min((int) $page, 1_000_000)) : 1;

        return Inertia::render('admin/users/index', [
            'users' => $goApi->adminUsers($filters, $page),
            'filters' => $filters,
            'roles' => $goApi->adminUserRoleOptions(),
        ]);
    }

    public function create(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/users/create', [
            'roles' => $goApi->adminUserRoleOptions(),
        ]);
    }

    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $user = $goApi->createAdminUser($request->all());

        return redirect()->route('admin.users.index')
            ->with('success', "Pengguna {$user['name']} berhasil ditambahkan.");
    }

    public function edit(int $user, GoHelpdeskApi $goApi): Response
    {
        $userData = $goApi->adminUser($user);

        return Inertia::render('admin/users/edit', [
            'user' => $userData,
            'roles' => $goApi->adminUserRoleOptions(),
        ]);
    }

    public function update(Request $request, int $user, GoHelpdeskApi $goApi): RedirectResponse
    {
        $userData = $goApi->updateAdminUser($user, $request->all());

        return redirect()->route('admin.users.index')
            ->with('success', "Pengguna {$userData['name']} berhasil diperbarui.");
    }

    public function destroy(int $user, GoHelpdeskApi $goApi): RedirectResponse
    {
        $result = $goApi->deleteAdminUser($user);
        if (! $result['deleted']) {
            return redirect()->route('admin.users.index')
                ->with('error', 'Superadmin utama tidak dapat dihapus.');
        }

        return redirect()->route('admin.users.index')
            ->with('success', "Pengguna {$result['name']} berhasil dihapus.");
    }
}
