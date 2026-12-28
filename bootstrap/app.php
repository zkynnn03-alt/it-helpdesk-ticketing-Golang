<?php

use App\Http\Middleware\CheckPermission;
use App\Http\Middleware\CheckRole;
use App\Http\Middleware\GoSessionContext;
use App\Http\Middleware\HandleAppearance;
use App\Http\Middleware\HandleInertiaRequests;
use App\Http\Middleware\RequireGoSession;
use App\Http\Middleware\ShareUnreadCount;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\Middleware\AddLinkHeadersForPreloadedAssets;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Symfony\Component\HttpKernel\Exception\HttpExceptionInterface;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        commands: __DIR__.'/../routes/console.php',
        channels: __DIR__.'/../routes/channels.php',
        health: '/up',
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->encryptCookies(except: ['appearance', 'sidebar_state', 'helpdesk_session']);

        $middleware->web(append: [
            GoSessionContext::class,
            HandleAppearance::class,
            HandleInertiaRequests::class,
            AddLinkHeadersForPreloadedAssets::class,
        ]);

        $middleware->alias([
            'share.unread.count' => ShareUnreadCount::class,
            'go.auth' => RequireGoSession::class,
            'check.role' => CheckRole::class,
            'check.permission' => CheckPermission::class,
        ]);
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->shouldRenderJsonWhen(
            fn (Request $request) => $request->is('api/*') || $request->expectsJson(),
        );

        $exceptions->render(function (HttpExceptionInterface $exception, Request $request) {
            if ($exception->getStatusCode() !== 403 || $request->expectsJson()) {
                return null;
            }

            $canAccessDashboard = $request->user() !== null;
            $message = $exception->getMessage();

            if ($message === '' || $message === 'This action is unauthorized.') {
                $message = 'Anda tidak memiliki izin yang diperlukan untuk mengakses halaman ini.';
            }

            return Inertia::render('errors/403', [
                'message' => $message,
                'nextUrl' => $canAccessDashboard ? '/admin/dashboard' : '/login',
                'nextLabel' => $canAccessDashboard ? 'Kembali ke dashboard' : 'Masuk',
            ])->toResponse($request)->setStatusCode(403);
        });
    })->create();
