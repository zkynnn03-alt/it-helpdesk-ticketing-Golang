<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;
use Symfony\Component\HttpFoundation\Response as HttpResponse;

class ReportController extends Controller
{
    /**
     * Laporan Dasar Helpdesk (A-08).
     */
    public function index(Request $request, GoHelpdeskApi $goApi): Response
    {
        $dateFrom = $request->input('date_from', now()->startOfMonth()->format('Y-m-d'));
        $dateTo = $request->input('date_to', now()->format('Y-m-d'));

        return Inertia::render('admin/report', $goApi->adminReport($dateFrom, $dateTo));
    }

    /**
     * Export laporan ke CSV (Excel compatible).
     */
    public function export(Request $request, GoHelpdeskApi $goApi): HttpResponse
    {
        $dateFrom = $request->input('date_from', now()->startOfMonth()->format('Y-m-d'));
        $dateTo = $request->input('date_to', now()->format('Y-m-d'));

        $csv = $goApi->exportAdminReport($dateFrom, $dateTo, now()->format('d F Y H:i'));
        $filename = "laporan-helpdesk-{$dateFrom}-sd-{$dateTo}.csv";

        return response($csv, 200, [
            'Content-Type' => 'text/csv; charset=UTF-8',
            'Content-Disposition' => "attachment; filename=\"{$filename}\"",
        ]);
    }
}
