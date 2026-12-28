<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Models\Priority;
use App\Services\GoHelpdeskApi;
use App\Support\AppearanceColors;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class PriorityController extends Controller
{
    public function index(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/master/priorities', [
            'priorities' => $goApi->adminMasterData('priorities'),
        ]);
    }

    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:50'],
            'level' => ['required', 'integer', 'min:1', 'max:10'],
            'color_token' => ['nullable', 'string', 'max:30'],
            'color_hex' => ['nullable', 'string', 'regex:/^#[0-9A-Fa-f]{6}$/'],
        ]);

        $goApi->createAdminMasterData('priorities', [
            'name' => $validated['name'],
            'level' => $validated['level'],
            'color_token' => $validated['color_token'] ?? 'neutral',
            'color_hex' => strtoupper(
                $validated['color_hex'] ?? Priority::DEFAULT_COLORS[$validated['name']] ?? '#64748B'
            ),
            'is_active' => true,
        ]);

        AppearanceColors::forget();

        return back()->with('success', "Prioritas '{$validated['name']}' berhasil ditambahkan.");
    }

    public function update(Request $request, int $priority, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'name' => ['required', 'string', 'max:50'],
            'level' => ['required', 'integer', 'min:1', 'max:10'],
            'color_token' => ['nullable', 'string', 'max:30'],
            'color_hex' => ['nullable', 'string', 'regex:/^#[0-9A-Fa-f]{6}$/'],
            'is_active' => ['required', 'boolean'],
        ]);

        $goApi->updateAdminMasterData('priorities', $priority, $validated);

        AppearanceColors::forget();

        return back()->with('success', "Prioritas '{$validated['name']}' berhasil diperbarui.");
    }

    public function destroy(int $priority, GoHelpdeskApi $goApi): RedirectResponse
    {
        $result = $goApi->deleteAdminMasterData('priorities', $priority);
        if (! $result['deleted']) {
            return back()->with('error', "Prioritas '{$result['name']}' tidak dapat dihapus karena sudah digunakan oleh tiket yang ada.");
        }

        AppearanceColors::forget();

        return back()->with('success', "Prioritas '{$result['name']}' berhasil dihapus.");
    }
}
