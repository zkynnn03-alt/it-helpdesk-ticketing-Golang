<?php

namespace App\Http\Controllers\Admin;

use App\Http\Controllers\Controller;
use App\Services\GoHelpdeskApi;
use Inertia\Inertia;
use Inertia\Response;

class DashboardController extends Controller
{
    /**
     * Tampilan Dashboard Superadmin (A-02).
     */
    public function index(GoHelpdeskApi $goApi): Response
    {
        return Inertia::render('admin/dashboard', $goApi->adminDashboard());
    }
}
