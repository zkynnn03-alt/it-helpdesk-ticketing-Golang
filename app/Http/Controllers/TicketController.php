<?php

namespace App\Http\Controllers;

use App\Services\GoHelpdeskApi;
use App\Support\ReporterDepartments;
use Carbon\Carbon;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;
use Inertia\Inertia;
use Inertia\Response;

class TicketController extends Controller
{
    /**
     * Form Buat Tiket oleh Guest (G-02).
     */
    public function create(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('guest/create-ticket', [
            'categories' => $goApi->activeCategories(),
            'departments' => ReporterDepartments::OPTIONS,
        ]);
    }

    /**
     * Simpan tiket baru dari Guest.
     */
    public function store(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $receipt = $goApi->createGuestTicket(
            $request->only([
                'reporter_name', 'reporter_department', 'reporter_floor', 'location',
                'category_id', 'description',
            ]),
            $request->ip(),
            $request->userAgent(),
        );

        return redirect()->route('guest.tickets.success', ['ticket_number' => $receipt['ticket_number']])
            ->with('success', "Tiket {$receipt['ticket_number']} berhasil dibuat.");
    }

    /**
     * Halaman Konfirmasi Tiket Berhasil Dibuat (G-03).
     */
    public function success(string $ticket_number, GoHelpdeskApi $goApi): Response
    {
        $receipt = $goApi->ticketSuccessReceipt($ticket_number);
        abort_if($receipt === null, 404);

        return Inertia::render('guest/ticket-success', [
            'ticket' => [
                'ticket_number' => $receipt['ticket_number'],
                'title' => $receipt['title'],
                'created_at' => Carbon::parse($receipt['created_at'])
                    ->timezone(config('app.timezone'))
                    ->format('d M Y, H:i'),
                'reporter_name' => $receipt['reporter_name'],
            ],
        ]);
    }

    /**
     * Halaman Form Cek Status Tiket (G-04).
     */
    public function checkStatus(Request $request, GoHelpdeskApi $goApi): Response
    {
        $filters = $request->validate([
            'search_type' => ['nullable', Rule::in(['ticket_number', 'reporter_name'])],
            'search_term' => ['nullable', 'string', 'max:100'],
            'reporter_name' => ['nullable', 'string', 'max:100'],
            'page' => ['nullable', 'integer', 'min:1', 'max:1000000'],
        ]);
        $searchType = $filters['search_type'] ?? (isset($filters['reporter_name']) ? 'reporter_name' : 'ticket_number');
        $searchTerm = trim($filters['search_term'] ?? $filters['reporter_name'] ?? '');

        $tickets = null;
        if ($searchType === 'reporter_name' && $searchTerm !== '') {
            $tickets = $goApi->searchPublicTickets($searchTerm, (int) ($filters['page'] ?? 1));
        }

        return Inertia::render('guest/check-status', [
            'search' => [
                'type' => $searchType,
                'term' => $searchTerm,
            ],
            'tickets' => $tickets,
        ]);
    }

    /**
     * Proses pencarian nomor tiket untuk Guest.
     */
    public function findStatus(Request $request, GoHelpdeskApi $goApi): RedirectResponse
    {
        $validated = $request->validate([
            'search_type' => ['nullable', Rule::in(['ticket_number', 'reporter_name'])],
            'search_term' => ['nullable', 'string', 'max:100'],
            'ticket_number' => ['nullable', 'string', 'max:100'],
        ], [
            'search_term.max' => 'Pencarian tidak boleh lebih dari 100 karakter.',
        ]);

        $searchType = $validated['search_type'] ?? 'ticket_number';
        $searchTerm = trim($validated['search_term'] ?? $validated['ticket_number'] ?? '');

        if ($searchTerm === '') {
            return back()->withErrors([
                'search_term' => 'Masukkan nomor tiket atau nama pelapor terlebih dahulu.',
            ])->withInput();
        }

        if ($searchType === 'reporter_name') {
            return redirect()->route('guest.tickets.check-status', [
                'search_type' => 'reporter_name',
                'search_term' => $searchTerm,
            ]);
        }

        $inputNumber = strtoupper($searchTerm);
        $ticket = $goApi->publicTicket($inputNumber);

        if (! $ticket) {
            return back()->withErrors([
                'search_term' => 'Nomor tiket tidak ditemukan. Periksa kembali nomor yang Anda masukkan.',
            ])->withInput();
        }

        return redirect()->route('guest.tickets.status', ['ticket_number' => $ticket['ticket_number']]);
    }

    /**
     * Halaman Detail Status yang Aman untuk Guest (G-05).
     *
     * Hanya menampilkan data publik/aman sesuai PRD 6.2:
     * - Nomor tiket, judul, kategori, status terkini, tanggal dibuat,
     *   terakhir diperbarui, dan ringkasan penyelesaian (bila ada).
     * - Nama PIC ditampilkan jika sudah ditugaskan (informasi aman per PRD).
     * - TIDAK menampilkan catatan teknis internal atau riwayat sensitif.
     */
    public function guestDetail(string $ticket_number, GoHelpdeskApi $goApi): Response
    {
        $ticket = $goApi->publicTicket($ticket_number);
        abort_if($ticket === null, 404);

        return Inertia::render('guest/ticket-status', [
            'ticket' => [
                'ticket_number' => $ticket['ticket_number'],
                'title' => $ticket['title'],
                'status' => [
                    'name' => $ticket['status']['name'] ?? null,
                    'system_key' => $ticket['status']['system_key'] ?? null,
                    'color_token' => $ticket['status']['color_token'] ?? null,
                    'color_hex' => $ticket['status']['color_hex'] ?? null,
                ],
                'created_at' => Carbon::parse($ticket['created_at'])
                    ->timezone(config('app.timezone'))
                    ->format('d M Y, H:i'),
                'resolved_at' => isset($ticket['resolved_at'])
                    ? Carbon::parse($ticket['resolved_at'])->timezone(config('app.timezone'))->format('d M Y, H:i')
                    : null,
            ],
        ]);
    }
}
