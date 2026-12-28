<?php

use App\Http\Controllers\Admin\ActivityLogController as AdminActivityLogController;
use App\Http\Controllers\Admin\CategoryController as AdminCategoryController;
use App\Http\Controllers\Admin\DashboardController as AdminDashboardController;
use App\Http\Controllers\Admin\DepartmentController as AdminDepartmentController;
use App\Http\Controllers\Admin\NotificationController as AdminNotificationController;
use App\Http\Controllers\Admin\PermissionController as AdminPermissionController;
use App\Http\Controllers\Admin\PriorityController as AdminPriorityController;
use App\Http\Controllers\Admin\ReportController as AdminReportController;
use App\Http\Controllers\Admin\RoleController as AdminRoleController;
use App\Http\Controllers\Admin\StatusController as AdminStatusController;
use App\Http\Controllers\Admin\TicketController as AdminTicketController;
use App\Http\Controllers\Admin\UserController as AdminUserController;
use App\Http\Controllers\Auth\GoSessionController;
use App\Http\Controllers\Auth\GoPasswordResetController;
use App\Http\Controllers\GuestController;
use App\Http\Controllers\TicketController;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
use Laravel\Fortify\Http\Controllers\AuthenticatedSessionController;
use Laravel\Fortify\Http\Controllers\NewPasswordController;
use Laravel\Fortify\Http\Controllers\PasswordResetLinkController;

Route::post('/go-login', [GoSessionController::class, 'store'])->name('go.login');
Route::post('/go-logout', [GoSessionController::class, 'destroy'])->name('go.logout');

Route::middleware('guest')->group(function () {
    Route::get('/login', [AuthenticatedSessionController::class, 'create'])->name('login');
    Route::get('/forgot-password', [PasswordResetLinkController::class, 'create'])->name('password.request');
    Route::post('/forgot-password', [GoPasswordResetController::class, 'requestLink'])
        ->middleware('throttle:5,1')
        ->name('password.email');
    Route::get('/reset-password/{token}', [NewPasswordController::class, 'create'])->name('password.reset');
    Route::post('/reset-password', [GoPasswordResetController::class, 'reset'])->name('password.update');
});

// ── Rute Guest (Karyawan / Pelapor tanpa login) ─────────────────────────────────

Route::get('/', [GuestController::class, 'home'])->name('home');

Route::get('/buat-tiket', [TicketController::class, 'create'])->name('guest.tickets.create');
Route::post('/buat-tiket', [TicketController::class, 'store'])
    ->middleware('throttle:10,1')
    ->name('guest.tickets.store');

Route::get('/tiket/{ticket_number}/sukses', [TicketController::class, 'success'])->name('guest.tickets.success');

Route::get('/cek-status', [TicketController::class, 'checkStatus'])->name('guest.tickets.check-status');
Route::post('/cek-status', [TicketController::class, 'findStatus'])
    ->middleware('throttle:20,1')
    ->name('guest.tickets.find-status');

Route::get('/status/{ticket_number}', [TicketController::class, 'guestDetail'])->name('guest.tickets.status');

// Keep the previous URL working while directing searches to the combined status page.
Route::get('/tiket-saya', function (Request $request) {
    return redirect()->route('guest.tickets.check-status', [
        'search_type' => 'reporter_name',
        'search_term' => $request->query('reporter_name', ''),
    ]);
});

// ── Rute Superadmin (Wajib Login) ──────────────────────────────────────────────

Route::redirect('/admin/login', '/login')->name('admin.login');
Route::redirect('/admin', '/admin/dashboard');

Route::prefix('admin')
    ->middleware(['go.auth', 'share.unread.count'])
    ->name('admin.')
    ->group(function () {
        Route::get('/dashboard', [AdminDashboardController::class, 'index'])->name('dashboard');

        // Pengelolaan Tiket
        Route::get('/tiket', [AdminTicketController::class, 'index'])->name('tickets.index');
        Route::get('/tiket/buat', [AdminTicketController::class, 'create'])
            ->middleware('check.role:Superadmin,IT Staff')
            ->name('tickets.create');
        Route::post('/tiket', [AdminTicketController::class, 'store'])
            ->middleware('check.role:Superadmin,IT Staff')
            ->name('tickets.store');
        Route::get('/tiket/{ticket}', [AdminTicketController::class, 'show'])->name('tickets.show');
        Route::get('/tiket/{ticket}/edit', [AdminTicketController::class, 'edit'])
            ->middleware('check.role:Superadmin,IT Staff')
            ->name('tickets.edit');
        Route::put('/tiket/{ticket}', [AdminTicketController::class, 'update'])
            ->middleware('check.role:Superadmin,IT Staff')
            ->name('tickets.update');
        Route::post('/tiket/{ticket}/selesaikan', [AdminTicketController::class, 'resolve'])
            ->middleware('check.role:Superadmin,IT Staff')
            ->name('tickets.resolve');
        Route::post('/tiket/{ticket}/ambil-alih', [AdminTicketController::class, 'takeOver'])
            ->middleware('check.role:Superadmin')
            ->name('tickets.take-over');
        Route::post('/tiket/{ticket}/buka-kembali', [AdminTicketController::class, 'reopen'])
            ->middleware('check.role:Superadmin')
            ->name('tickets.reopen');
        Route::delete('/tiket/{ticket}', [AdminTicketController::class, 'destroy'])
            ->middleware('check.role:Superadmin')
            ->name('tickets.destroy');
        Route::get('/tiket/{ticket}/bukti/{attachment}', [AdminTicketController::class, 'proof'])
            ->middleware('check.role:Superadmin,IT Staff')
            ->name('tickets.proof');

        // Master Data
        Route::resource('master/kategori', AdminCategoryController::class)
            ->names('categories')
            ->parameters(['kategori' => 'category'])
            ->except(['create', 'show', 'edit']);

        Route::resource('master/prioritas', AdminPriorityController::class)
            ->names('priorities')
            ->parameters(['prioritas' => 'priority'])
            ->except(['create', 'show', 'edit']);

        Route::resource('master/status', AdminStatusController::class)
            ->names('statuses')
            ->parameters(['status' => 'status'])
            ->except(['create', 'show', 'edit']);

        Route::resource('master/departemen', AdminDepartmentController::class)
            ->names('departments')
            ->parameters(['departemen' => 'department'])
            ->except(['create', 'show', 'edit']);

        // Laporan Dasar
        Route::get('/laporan', [AdminReportController::class, 'index'])->name('report.index');
        Route::get('/laporan/export', [AdminReportController::class, 'export'])->name('report.export');

        // Notifikasi
        Route::get('/notifikasi', [AdminNotificationController::class, 'index'])->name('notifications.index');
        Route::patch('/notifikasi/{id}/baca', [AdminNotificationController::class, 'markAsRead'])->name('notifications.mark-as-read');
        Route::patch('/notifikasi/semua-baca', [AdminNotificationController::class, 'markAllAsRead'])->name('notifications.mark-all-as-read');

        // Manajemen Pengguna (RBAC)
        Route::prefix('users')
            ->name('users.')
            ->controller(AdminUserController::class)
            ->middleware('can:manage users')
            ->group(function () {
                Route::get('/', 'index')->name('index');
                Route::get('/create', 'create')->name('create');
                Route::post('/', 'store')->name('store');
                Route::get('/{user}/edit', 'edit')->name('edit');
                Route::put('/{user}', 'update')->name('update');
                Route::delete('/{user}', 'destroy')->name('destroy');
            });

        // Manajemen Role (RBAC)
        Route::prefix('roles')
            ->name('roles.')
            ->controller(AdminRoleController::class)
            ->middleware('can:manage roles')
            ->group(function () {
                Route::get('/', 'index')->name('index');
                Route::get('/create', 'create')->name('create');
                Route::post('/', 'store')->name('store');
                Route::get('/{role}/edit', 'edit')->name('edit');
                Route::put('/{role}', 'update')->name('update');
                Route::delete('/{role}', 'destroy')->name('destroy');
            });

        // Daftar Izin (RBAC)
        Route::prefix('permissions')
            ->name('permissions.')
            ->controller(AdminPermissionController::class)
            ->middleware('can:view activity log')
            ->group(function () {
                Route::get('/', 'index')->name('index');
            });

        // Log Aktivitas
        Route::get('/logs/activity', [AdminActivityLogController::class, 'index'])->name('activity-logs.index')
            ->middleware('can:view activity log');
    });
