import { usePage } from '@inertiajs/react';
import type { SharedProps } from '@/types/ui';
import { useCallback, useEffect, useRef, useState } from 'react';

type EchoInstance = NonNullable<
    ReturnType<typeof import('@/echo').getEcho>
>;

type ReverbNotificationEvent = {
    unread_count?: number;
} & Record<string, unknown>;

type UseReverbNotificationsOptions = {
    onNewTicket?: (payload: ReverbNotificationEvent) => void;
    onTicketResolved?: (payload: ReverbNotificationEvent) => void;
};

export function useReverbNotifications(
    options: UseReverbNotificationsOptions = {},
) {
    const { auth } = usePage<SharedProps>().props;
    const [isConnected, setIsConnected] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [subscriptionReady, setSubscriptionReady] = useState(false);

    // Opsi disimpan di ref agar callback inline tidak memicu subscribe ulang setiap render.
    const optionsRef = useRef(options);
    useEffect(() => {
        optionsRef.current = options;
    });

    const userId = auth?.user?.id;

    const subscribe = useCallback((echo: EchoInstance) => {
        if (!userId) {
            setIsConnected(false);
            setSubscriptionReady(false);
            return;
        }

        console.log('[Reverb] Subscribing to channel: notifications.' + userId);

        const channel = `notifications.${userId}`;
        const subscription = echo.private(channel);

        subscription.listen(
            'NewTicketNotification',
            (event: ReverbNotificationEvent) => {
                console.log('[Reverb] Received NewTicketNotification:', event);
                optionsRef.current.onNewTicket?.(event);
            },
        );

        subscription.listen(
            'TicketResolvedBroadcastEvent',
            (event: ReverbNotificationEvent) => {
                console.log('[Reverb] Received TicketResolvedBroadcastEvent:', event);
                optionsRef.current.onTicketResolved?.(event);
            },
        );

        subscription.error((err: unknown) => {
            const message =
                err instanceof Error ? err.message : String(err ?? '');
            setError(message || 'Reverb subscription error');
            console.error('[Reverb] Subscription error:', err);
        });

        setSubscriptionReady(true);

        return () => {
            console.log(
                '[Reverb] Unsubscribing from channel: notifications.' + userId,
            );
            subscription.unsubscribe();
            setSubscriptionReady(false);
        };
    }, [userId]);

    useEffect(() => {
        let disposed = false;
        let cleanup: (() => void) | undefined;

        void import('@/echo')
            .then(({ getEcho }) => {
                if (disposed) {
                    return;
                }

                const echo = getEcho();

                if (!echo) {
                    return;
                }

                const connection = echo.connector.pusher.connection;
                const handleConnected = () => {
                    console.log('[Reverb] Connected');
                    setIsConnected(true);
                    setError(null);
                };
                const handleDisconnected = () => {
                    console.log('[Reverb] Disconnected');
                    setIsConnected(false);
                };
                const handleError = (err: unknown) => {
                    console.error('[Reverb] Connection error:', err);
                    setIsConnected(false);
                    setError(
                        err instanceof Error
                            ? err.message
                            : String(err ?? 'Reverb connection error'),
                    );
                };

                connection.bind('connected', handleConnected);
                connection.bind('disconnected', handleDisconnected);
                connection.bind('error', handleError);
                const unsubscribe = subscribe(echo);

                cleanup = () => {
                    connection.unbind('connected', handleConnected);
                    connection.unbind('disconnected', handleDisconnected);
                    connection.unbind('error', handleError);
                    unsubscribe?.();
                };
            })
            .catch((err: unknown) => {
                if (disposed) {
                    return;
                }

                const message =
                    err instanceof Error ? err.message : String(err ?? '');
                setError(message || 'Reverb initialization error');
                console.error('[Reverb] Initialization error:', err);
            });

        return () => {
            disposed = true;
            cleanup?.();
        };
    }, [subscribe]);

    return { isConnected, error, subscriptionReady };
}
