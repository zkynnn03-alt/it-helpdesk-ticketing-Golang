import { createInertiaApp } from '@inertiajs/react';
import { GlobalLoadingBar } from '@/components/global-loading-bar';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { initializeTheme } from '@/hooks/use-appearance';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';

const appName = import.meta.env.VITE_APP_NAME || 'Laravel';

void createInertiaApp({
    title: (title) => (title ? `${title} - ${appName}` : appName),
    layout: (name) => {
        switch (true) {
            case name === 'welcome':
            case name.startsWith('guest/'):
            case name.startsWith('admin/'): // Halaman admin membawa AdminLayout sendiri (mirip guest)
                return null;
            case name.startsWith('auth/'):
                return AuthLayout;
            default:
                return AppLayout;
        }
    },
    strictMode: true,
    withApp(app) {
        return (
            <TooltipProvider delayDuration={0}>
                <GlobalLoadingBar />
                {app}
                <Toaster position="top-right" richColors closeButton />
            </TooltipProvider>
        );
    },
    progress: {
        delay: 60,
        color: '#2563EB',
        includeCSS: false,
        showSpinner: false,
    },
});

if (typeof window !== 'undefined') {
    void import('@/echo')
            .then(({ getEcho }) => {
                const echo = getEcho();

                if (!echo) {
                    return;
                }

            echo.connector.pusher.connection.bind('connected', () => {
                console.log('Reverb connected');
            });

            echo.connector.pusher.connection.bind(
                'error',
                (error: unknown) => {
                    console.error('Reverb error', error);
                },
            );
        })
        .catch((error: unknown) => {
            console.error('Failed to initialize Reverb', error);
        });
}

// This will set light / dark mode on load...
initializeTheme();
