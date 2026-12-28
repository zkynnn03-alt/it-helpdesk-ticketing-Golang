<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use App\Support\AppearanceColors;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class StatusController extends Controller
{
    /**
     * Master status beserta jumlah tiket dan warna badge.
     */
    public function index(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/master/statuses', [
            'statuses' => $goApi->adminMasterData('statuses'),
        ]);
    }

    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:50'],
            'order' => ['required', 'integer', 'min:1', 'max:100'],
            'color_hex' => ['nullable', 'string', 'regex:/^#[0-9A-Fa-f]{6}$/'],
            'is_active' => ['nullable', 'boolean'],
        ]);

        $goApi->createAdminMasterData('statuses', [
            'name' => $validated['name'],
            'order' => $validated['order'],
            'color_hex' => strtoupper($validated['color_hex'] ?? '#64748B'),
            'color_token' => 'neutral',
            'is_active' => $validated['is_active'] ?? true,
        ]);

        AppearanceColors::forget();

        return back()->with('success', "Status '{$validated['name']}' berhasil ditambahkan.");
    }

    public function update(Request $request, int $status, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:50'],
            'order' => ['required', 'integer', 'min:1', 'max:100'],
            'color_hex' => ['nullable', 'string', 'regex:/^#[0-9A-Fa-f]{6}$/'],
            'is_active' => ['required', 'boolean'],
        ]);

        $goApi->updateAdminMasterData('statuses', $status, $validated);

        AppearanceColors::forget();

        return back()->with('success', "Status '{$validated['name']}' berhasil diperbarui.");
    }

    public function destroy(int $status, GoHelpdeskApi $goApi): RedirectResponse
    {
        $result = $goApi->deleteAdminMasterData('statuses', $status);
        if (! $result['deleted']) {
            return back()->with('error', "Status '{$result['name']}' tidak dapat dihapus karena sudah digunakan oleh tiket yang ada.");
        }

        AppearanceColors::forget();

        return back()->with('success', "Status '{$result['name']}' berhasil dihapus.");
    }
}
