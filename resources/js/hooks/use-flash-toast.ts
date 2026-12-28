import { usePage } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import { toast } from 'sonner';

type SharedProps = {
    flash?: {
        success?: string | (() => string | null);
        error?: string | (() => string | null);
        status?: string | (() => string | null);
    };
    errors?: Record<string, string | string[]>;
};

const resolveMessage = (message?: string | (() => string | null)) =>
    typeof message === 'function' ? message() : message;

export function useFlashToast(): void {
    const { props } = usePage<SharedProps>();
    const lastHandledPropsRef = useRef<SharedProps | null>(null);
    const { flash, errors } = props;
    const successMessage = resolveMessage(flash?.success);
    const errorMessage = resolveMessage(flash?.error);
    const statusMessage = resolveMessage(flash?.status);
    const validationErrors = Object.entries(errors ?? {}).flatMap(([field, message]) =>
        (Array.isArray(message) ? message : [message])
            .filter((item): item is string => typeof item === 'string' && item.length > 0)
            .map((item) => ({ field, message: item })),
    );
    const firstValidationError = validationErrors[0];

    useEffect(() => {
        if (lastHandledPropsRef.current === props) {
            return;
        }
        lastHandledPropsRef.current = props;

        if (errorMessage) {
            toast.error('Tindakan tidak berhasil', { description: errorMessage });
            return;
        }

        if (successMessage) {
            toast.success('Berhasil', { description: successMessage });
            return;
        }

        if (statusMessage) {
            toast.info('Informasi', { description: statusMessage });
            return;
        }

        if (firstValidationError) {
            const additionalErrors = validationErrors.length - 1;
            const description = `${firstValidationError.message}${
                additionalErrors > 0 ? ` (+${additionalErrors} kesalahan lainnya)` : ''
            }`;
            toast.error('Periksa kembali data yang dimasukkan', { description });
        }
    }, [
        props,
        errorMessage,
        successMessage,
        statusMessage,
        firstValidationError,
        validationErrors.length,
    ]);
}
