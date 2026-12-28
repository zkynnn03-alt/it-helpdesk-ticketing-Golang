<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class CategoryController extends Controller
{
    public function index(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/master/categories', [
            'categories' => $goApi->adminMasterData('categories'),
        ]);
    }

    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'description' => ['nullable', 'string', 'max:500'],
        ]);

        $goApi->createAdminMasterData('categories', [
            ...$validated,
            'is_active' => true,
        ]);

        return back()->with('success', "Kategori '{$validated['name']}' berhasil ditambahkan.");
    }

    public function update(Request $request, int $category, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'description' => ['nullable', 'string', 'max:500'],
            'is_active' => ['required', 'boolean'],
        ]);

        $goApi->updateAdminMasterData('categories', $category, $validated);

        return back()->with('success', "Kategori '{$validated['name']}' berhasil diperbarui.");
    }

    public function destroy(int $category, GoHelpdeskApi $goApi): RedirectResponse
    {
        $result = $goApi->deleteAdminMasterData('categories', $category);
        if (! $result['deleted']) {
            return back()->with('error', "Kategori '{$result['name']}' tidak dapat dihapus karena sudah digunakan oleh tiket yang ada.");
        }

        return back()->with('success', "Kategori '{$result['name']}' berhasil dihapus.");
    }
}
