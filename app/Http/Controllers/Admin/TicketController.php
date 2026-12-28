<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Http\Requests\Admin\ResolveTicketRequest;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;
use Symfony\Component\HttpFoundation\Response as HttpResponse;

class TicketController extends Controller
{
    /**
     * Daftar Tiket Superadmin dengan pencarian dan filter (A-03).
     */
    public function index(Request $request, GoHelpdeskApi $goApi): Response
    {
        $validated = $request->validate([
            'keyword' => ['nullable', 'string', 'max:100'],
            'status_id' => ['nullable', 'integer', 'min:1'],
            'priority_id' => ['nullable', 'integer', 'min:1'],
            'category_id' => ['nullable', 'integer', 'min:1'],
            'department_id' => ['nullable', 'integer', 'min:1'],
            'pic_id' => ['nullable', 'integer', 'min:1'],
            'reporter_name' => ['nullable', 'string', 'max:100'],
            'date_from' => ['nullable', 'date_format:Y-m-d'],
            'date_to' => ['nullable', 'date_format:Y-m-d'],
            'page' => ['nullable', 'integer', 'min:1', 'max:1000000'],
        ]);

        $filters = array_intersect_key($validated, array_flip([
            'keyword', 'status_id', 'priority_id', 'category_id',
            'department_id', 'pic_id', 'reporter_name', 'date_from', 'date_to',
        ]));
        $tickets = $goApi->adminTickets(
            array_map(static fn ($value): string => (string) $value, $filters),
            (int) ($validated['page'] ?? 1),
        );

        $options = $goApi->adminTicketCreateOptions();

        return Inertia::render('admin/tickets/index', [
            'tickets' => $tickets,
            'filters' => $filters,
            'categories' => $options['categories'],
            'departments' => $options['departments'],
            'priorities' => $options['priorities'],
            'statuses' => $options['statuses'],
            'picUsers' => $options['picUsers'],
            'canDelete' => $request->user()?->hasApplicationRole('Superadmin') ?? false,
        ]);
    }

    /**
     * Form Buat Tiket atas Nama Karyawan (A-05).
     */
    public function create(GoHelpdeskApi $goApi): Response
    {
        $options = $goApi->adminTicketCreateOptions();

        return Inertia::render('admin/tickets/create', [
            'categories' => $options['categories'],
            'departments' => $options['departments'],
            'priorities' => $options['priorities'],
            'statuses' => $options['statuses'],
            'picUsers' => $options['picUsers'],
        ]);
    }

    /**
     * Simpan tiket yang dibuat Superadmin atas nama karyawan (A-05).
     */
    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $adminUser = $request->user();
        $actorType = $adminUser->hasApplicationRole('Superadmin') ? 'Superadmin' : 'IT Staff';
        $result = $goApi->createAdminTicket(
            ticket: $request->only([
                'reporter_name', 'reporter_department', 'reporter_floor', 'location',
                'title', 'description', 'category_id', 'department_id', 'priority_id',
                'pic_id', 'status_id',
            ]),
            actorId: (int) $adminUser->id,
            actorName: $adminUser->name,
            actorType: $actorType,
            ipAddress: $request->ip(),
            userAgent: $request->userAgent(),
        );
        if (! $result['created']) {
            return back()->withInput()->with('error', $result['message'] ?? 'Tiket tidak dapat dibuat.');
        }

        return redirect()->route('admin.tickets.show', $result['id'])
            ->with('success', "Tiket {$result['ticket_number']} berhasil dicatat atas nama karyawan.");
    }

    /**
     * Detail Tiket Superadmin (A-04).
     */
    public function show(Request $request, int $ticket, GoHelpdeskApi $goApi): Response
    {
        $detail = $goApi->adminTicketDetail($ticket, (int) $request->user()->id);

        return Inertia::render('admin/tickets/show', [
            'ticket' => $detail['ticket'],
            'priorities' => $detail['priorities'],
            'statuses' => $detail['statuses'],
            'departments' => $detail['departments'],
            'picUsers' => $detail['picUsers'],
            'lock' => $detail['lock'],
        ]);
    }

    /**
     * Form Penanganan / Edit Tiket (A-06).
     */
    public function edit(Request $request, int $ticket, GoHelpdeskApi $goApi): Response
    {
        $detail = $goApi->adminTicketDetail($ticket, (int) $request->user()->id);

        return Inertia::render('admin/tickets/edit', [
            'ticket' => $detail['ticket'],
            'priorities' => $detail['priorities'],
            'statuses' => $detail['statuses'],
            'allowedStatusIds' => $detail['allowed_status_ids'],
            'canBeResolved' => $detail['ticket']['can_be_resolved'],
            'picUsers' => $detail['picUsers'],
            'lock' => $detail['lock'],
        ]);
    }

    /**
     * Simpan pembaruan status, PIC, prioritas, dan catatan penanganan (A-06).
     */
    public function update(Request $request, int $ticket, GoHelpdeskApi $goApi): RedirectResponse
    {
        $adminUser = $request->user();
        $result = $goApi->updateAdminTicket(
            ticketId: $ticket,
            update: $request->only([
                'priority_id',
                'department_id',
                'pic_id',
                'status_id',
                'resolution_notes',
                'note',
            ]),
            actorId: (int) $adminUser->id,
            actorName: $adminUser->name,
            actorType: $adminUser->hasApplicationRole('Superadmin') ? 'Superadmin' : 'IT Staff',
            lockMinutes: (int) config('tickets.lock_minutes', 30),
            ipAddress: $request->ip(),
            userAgent: $request->userAgent(),
        );

        if (! $result['updated']) {
            return back()->with('error', $result['message'] ?? 'Tiket tidak dapat diperbarui.');
        }

        return redirect()->route('admin.tickets.show', $ticket)
            ->with('success', "Perubahan tiket {$result['ticket_number']} berhasil disimpan.");
    }

    /**
     * Lepas lock PIC lain secara eksplisit (khusus Superadmin).
     */
    public function takeOver(Request $request, int $ticket, GoHelpdeskApi $goApi): RedirectResponse
    {
        $adminUser = $request->user();
        $result = $goApi->takeOverAdminTicket(
            ticketId: $ticket,
            actorId: (int) $adminUser->id,
            actorName: $adminUser->name,
            ipAddress: $request->ip(),
            userAgent: $request->userAgent(),
        );

        if (! $result['updated']) {
            return back()->with('error', $result['message'] ?? 'Lock tiket tidak dapat dilepas.');
        }

        return back()->with('success', "Lock tiket {$result['ticket_number']} berhasil dilepas. Anda dapat memperbarui tiket sekarang.");
    }

    /**
     * Selesaikan tiket dengan bukti foto (opsional).
     */
    public function resolve(
        ResolveTicketRequest $request,
        int $ticket,
        GoHelpdeskApi $goApi,
    ): RedirectResponse {
        $adminUser = $request->user();
        $result = $goApi->resolveAdminTicket(
            ticketId: $ticket,
            resolution: $request->only(['resolution_notes', 'note']),
            proof: $request->file('proof_photo'),
            actorId: (int) $adminUser->id,
            actorName: $adminUser->name,
            actorType: $adminUser->hasApplicationRole('Superadmin') ? 'Superadmin' : 'IT Staff',
            lockMinutes: (int) config('tickets.lock_minutes', 30),
            ipAddress: $request->ip(),
            userAgent: $request->userAgent(),
        );

        if (! $result['updated']) {
            return back()->with('error', $result['message'] ?? 'Tiket tidak dapat diselesaikan.');
        }

        return redirect()->route('admin.tickets.show', $ticket)
            ->with('success', "Tiket {$result['ticket_number']} berhasil diselesaikan.");
    }

    /**
     * Tampilkan bukti foto penyelesaian dari disk privat melalui Go.
     */
    public function proof(int $ticket, int $attachment, GoHelpdeskApi $goApi): HttpResponse
    {
        $response = $goApi->adminTicketProof($ticket, $attachment);
        if (in_array($response->status(), [400, 404], true)) {
            abort(404);
        }

        return response($response->body(), 200, [
            'Content-Type' => $response->header('Content-Type', 'application/octet-stream'),
            'Content-Disposition' => $response->header('Content-Disposition', 'inline'),
            'Cache-Control' => 'private, no-store',
            'X-Content-Type-Options' => 'nosniff',
        ]);
    }

    /**
     * Buka kembali tiket Resolved. Hanya Superadmin.
     */
    public function reopen(Request $request, int $ticket, GoHelpdeskApi $goApi): RedirectResponse
    {
        $adminUser = $request->user();
        $result = $goApi->reopenAdminTicket(
            ticketId: $ticket,
            note: $request->input('note'),
            actorId: (int) $adminUser->id,
            actorName: $adminUser->name,
            ipAddress: $request->ip(),
            userAgent: $request->userAgent(),
        );

        if (! $result['updated']) {
            return back()->with('error', $result['message'] ?? 'Tiket tidak dapat dibuka kembali.');
        }

        return back()->with('success', "Tiket {$result['ticket_number']} berhasil dibuka kembali.");
    }

    /**
     * Hapus tiket beserta riwayat, bukti foto, dan notifikasinya.
     * Hanya Superadmin.
     */
    public function destroy(Request $request, int $ticket, GoHelpdeskApi $goApi): RedirectResponse
    {
        $adminUser = $request->user();
        $result = $goApi->deleteAdminTicket(
            ticketId: $ticket,
            actorId: (int) $adminUser->id,
            actorName: $adminUser->name,
            ipAddress: $request->ip(),
            userAgent: $request->userAgent(),
        );

        return redirect()
            ->route('admin.tickets.index')
            ->with('success', "Tiket {$result['ticket_number']} berhasil dihapus.");
    }
}
