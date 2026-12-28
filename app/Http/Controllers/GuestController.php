<?php

namespace App\Http\Controllers;

use Inertia\Inertia;
use Inertia\Response;

class GuestController extends Controller
{
    /**
     * Tampilan Beranda Helpdesk (G-01).
     */
    public function home(): Response
    {
        return Inertia::render('guest/home');
    }
}
