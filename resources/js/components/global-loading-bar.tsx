import { router } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

export function GlobalLoadingBar() {
    const [activeCount, setActiveCount] = useState(0);
    const [showPill, setShowPill] = useState(false);
    const [initialSweep, setInitialSweep] = useState(true);
    const pillTimerRef = useRef<number | null>(null);

    // Light top bar sweep on full page load / browser refresh.
    useEffect(() => {
        const timer = window.setTimeout(() => {
            setInitialSweep(false);
        }, 420);

        return () => {
            window.clearTimeout(timer);
        };
    }, []);

    // Track Inertia requests and custom fetch actions globally.
    useEffect(() => {
        const shouldTrackVisit = (event: {
            detail: { visit: { showProgress?: boolean; prefetch?: boolean } };
        }) =>
            event.detail.visit.showProgress !== false &&
            !event.detail.visit.prefetch;

        const removeStart = router.on('start', (event) => {
            if (!shouldTrackVisit(event)) {
                return;
            }
            setActiveCount((count) => count + 1);
        });
        const removeFinish = router.on('finish', (event) => {
            if (!shouldTrackVisit(event)) {
                return;
            }
            setActiveCount((count) => Math.max(0, count - 1));
        });
        const handleCustomLoading = (event: Event) => {
            const delta =
                (event as CustomEvent<{ delta?: number }>).detail?.delta ?? 0;
            if (delta !== 0) {
                setActiveCount((count) => Math.max(0, count + delta));
            }
        };

        window.addEventListener('helpdesk:loading', handleCustomLoading);

        return () => {
            removeStart();
            removeFinish();
            window.removeEventListener('helpdesk:loading', handleCustomLoading);
        };
    }, []);

    // Delay the floating indicator pill slightly so instant visits never flicker.
    useEffect(() => {
        if (activeCount > 0) {
            if (pillTimerRef.current === null) {
                pillTimerRef.current = window.setTimeout(() => {
                    setShowPill(true);
                }, 150);
            }
            return;
        }

        if (pillTimerRef.current !== null) {
            window.clearTimeout(pillTimerRef.current);
            pillTimerRef.current = null;
        }
        setShowPill(false);
    }, [activeCount]);

    const isLoading = activeCount > 0;

    return (
        <>
            {(isLoading || initialSweep) && (
                <div
                    aria-hidden="true"
                    className="pointer-events-none fixed inset-x-0 top-0 z-50 h-[3px] overflow-hidden bg-[#174A8B]/10"
                >
                    <div
                        className={
                            isLoading
                                ? 'loading-bar-indeterminate h-full w-full bg-gradient-to-r from-[#174A8B] via-[#2563EB] to-[#60A5FA]'
                                : 'loading-bar-sweep h-full w-full bg-gradient-to-r from-[#174A8B] via-[#2563EB] to-[#60A5FA]'
                        }
                    />
                </div>
            )}

            {showPill && (
                <div
                    role="status"
                    aria-live="polite"
                    className="pointer-events-none fixed top-3 left-1/2 z-50 flex -translate-x-1/2 items-center gap-1.5 rounded-full border border-[#D9E0E8] bg-white/95 px-3 py-1 text-xs font-medium text-[#174A8B] shadow-sm backdrop-blur-xs"
                >
                    <Loader2 className="h-3.5 w-3.5 animate-spin text-[#2563EB]" />
                    <span>Memproses...</span>
                </div>
            )}
        </>
    );
}
