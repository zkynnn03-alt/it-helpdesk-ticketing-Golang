<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class DepartmentController extends Controller
{
    public function index(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/master/departments', [
            'departments' => $goApi->adminMasterData('departments'),
        ]);
    }

    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'code' => ['nullable', 'string', 'max:20'],
            'description' => ['nullable', 'string', 'max:500'],
        ]);

        $goApi->createAdminMasterData('departments', [
            ...$validated,
            'is_active' => true,
        ]);

        return back()->with('success', "Departemen '{$validated['name']}' berhasil ditambahkan.");
    }

    public function update(Request $request, int $department, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'code' => ['nullable', 'string', 'max:20'],
            'description' => ['nullable', 'string', 'max:500'],
            'is_active' => ['required', 'boolean'],
        ]);

        $goApi->updateAdminMasterData('departments', $department, $validated);

        return back()->with('success', "Departemen '{$validated['name']}' berhasil diperbarui.");
    }

    public function destroy(int $department, GoHelpdeskApi $goApi): RedirectResponse
    {
        $result = $goApi->deleteAdminMasterData('departments', $department);
        if (! $result['deleted']) {
            return back()->with('error', "Departemen '{$result['name']}' tidak dapat dihapus karena sudah digunakan oleh tiket yang ada.");
        }

        return back()->with('success', "Departemen '{$result['name']}' berhasil dihapus.");
    }
}
