import Swal from 'sweetalert2';

type ConfirmOptions = {
    title?: string;
    text?: string;
    confirmText?: string;
    cancelText?: string;
    confirmColor?: string;
};

export function useConfirm(options: ConfirmOptions = {}): (message?: string) => Promise<boolean> {
    const confirm = async (message?: string): Promise<boolean> => {
        const result = await Swal.fire({
            title: options.title || 'Apakah Anda yakin?',
            text: message || options.text,
            icon: 'warning',
            showCancelButton: true,
            confirmButtonText: options.confirmText || 'Ya, lanjutkan',
            cancelButtonText: options.cancelText || 'Batal',
            confirmButtonColor: options.confirmColor || '#B42318',
            reverseButtons: true,
        });

        return result.isConfirmed;
    };

    return confirm;
}
