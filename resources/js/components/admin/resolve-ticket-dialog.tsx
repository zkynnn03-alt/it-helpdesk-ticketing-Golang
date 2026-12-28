import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { useForm } from '@inertiajs/react';
import {
    Camera,
    CheckCircle2,
    ImagePlus,
    Loader2,
    Upload,
    X,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import type { ChangeEvent, FormEvent } from 'react';

const MAX_SIZE_BYTES = 5 * 1024 * 1024;
const ALLOWED_TYPES = ['image/jpeg', 'image/jpg', 'image/png', 'image/webp'];

type Props = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    ticket: {
        id: number;
        ticket_number: string;
        title: string;
    };
};

export default function ResolveTicketDialog({
    open,
    onOpenChange,
    ticket,
}: Props) {
    const cameraInputRef = useRef<HTMLInputElement>(null);
    const fileInputRef = useRef<HTMLInputElement>(null);
    const videoRef = useRef<HTMLVideoElement>(null);
    const streamRef = useRef<MediaStream | null>(null);
    const [file, setFile] = useState<File | null>(null);
    const [previewUrl, setPreviewUrl] = useState<string | null>(null);
    const [clientError, setClientError] = useState<string | null>(null);
    const [isCameraActive, setCameraActive] = useState(false);
    const [isCameraStarting, setCameraStarting] = useState(false);
    const [cameraError, setCameraError] = useState<string | null>(null);

    const form = useForm<{
        proof_photo: File | null;
        resolution_notes: string;
    }>({
        proof_photo: null,
        resolution_notes: '',
    });

    useEffect(() => {
        return () => {
            if (previewUrl) {
                URL.revokeObjectURL(previewUrl);
            }
        };
    }, [previewUrl]);

    // Kamera web (laptop/desktop): atribut `capture` pada input file diabaikan
    // browser desktop, sehingga pratinjau diambil lewat getUserMedia.
    useEffect(() => {
        if (!isCameraActive) {
            return;
        }

        if (!navigator.mediaDevices?.getUserMedia) {
            setCameraActive(false);
            setClientError(
                'Kamera tidak tersedia di browser ini. Gunakan "Pilih dari Galeri/File".',
            );

            return;
        }

        let cancelled = false;

        setCameraStarting(true);
        setCameraError(null);

        navigator.mediaDevices
            .getUserMedia({
                video: {
                    facingMode: 'environment',
                    width: { ideal: 1280 },
                    height: { ideal: 960 },
                },
                audio: false,
            })
            .then((stream) => {
                if (cancelled) {
                    stream.getTracks().forEach((track) => track.stop());

                    return;
                }

                streamRef.current = stream;

                if (videoRef.current) {
                    videoRef.current.srcObject = stream;
                    void videoRef.current.play().catch(() => undefined);
                }
            })
            .catch(() => {
                if (cancelled) {
                    return;
                }

                setCameraActive(false);
                setClientError(
                    'Tidak dapat mengakses kamera. Izinkan akses kamera di browser, lalu gunakan "Pilih dari Galeri/File" bila kamera tidak tersedia.',
                );
            })
            .finally(() => {
                if (!cancelled) {
                    setCameraStarting(false);
                }
            });

        return () => {
            cancelled = true;
            streamRef.current?.getTracks().forEach((track) => track.stop());
            streamRef.current = null;

            if (videoRef.current) {
                videoRef.current.srcObject = null;
            }
        };
    }, [isCameraActive]);

    const resetState = () => {
        if (previewUrl) {
            URL.revokeObjectURL(previewUrl);
        }

        setPreviewUrl(null);
        setFile(null);
        setClientError(null);
        setCameraActive(false);
        setCameraStarting(false);
        setCameraError(null);
        form.reset();
        form.clearErrors();

        if (cameraInputRef.current) {
            cameraInputRef.current.value = '';
        }
        if (fileInputRef.current) {
            fileInputRef.current.value = '';
        }
    };

    const handleOpenChange = (nextOpen: boolean) => {
        if (!nextOpen && form.processing) {
            return;
        }

        if (!nextOpen) {
            resetState();
        }

        onOpenChange(nextOpen);
    };

    const selectFile = (selected: File | null | undefined) => {
        setClientError(null);

        if (!selected) {
            return;
        }

        if (!ALLOWED_TYPES.includes(selected.type.toLowerCase())) {
            setClientError('Format foto harus JPG, JPEG, PNG, atau WebP.');
            return;
        }

        if (selected.size > MAX_SIZE_BYTES) {
            setClientError('Ukuran foto maksimal 5 MB.');
            return;
        }

        if (previewUrl) {
            URL.revokeObjectURL(previewUrl);
        }

        setFile(selected);
        setPreviewUrl(URL.createObjectURL(selected));
        form.setData('proof_photo', selected);
        form.clearErrors('proof_photo');
    };

    const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
        selectFile(event.target.files?.[0]);
    };

    const handleCameraClick = () => {
        const isTouchDevice =
            typeof window !== 'undefined' &&
            window.matchMedia('(pointer: coarse)').matches;

        // Perangkat sentuh memakai kamera native lewat atribut capture.
        if (isTouchDevice) {
            cameraInputRef.current?.click();

            return;
        }

        setClientError(null);
        setCameraError(null);
        setCameraActive(true);
    };

    const capturePhoto = () => {
        const video = videoRef.current;

        if (!video || video.videoWidth === 0) {
            setCameraError(
                'Kamera belum siap. Tunggu sebentar lalu coba lagi.',
            );

            return;
        }

        const canvas = document.createElement('canvas');
        canvas.width = video.videoWidth;
        canvas.height = video.videoHeight;

        const context = canvas.getContext('2d');

        if (!context) {
            setCameraError('Perangkat tidak mendukung pengambilan foto.');

            return;
        }

        context.drawImage(video, 0, 0, canvas.width, canvas.height);

        canvas.toBlob(
            (blob) => {
                if (!blob) {
                    setCameraError('Gagal memproses foto. Silakan coba lagi.');

                    return;
                }

                selectFile(
                    new File(
                        [blob],
                        `bukti-${ticket.ticket_number}-${Date.now()}.jpg`,
                        { type: 'image/jpeg' },
                    ),
                );
                setCameraActive(false);
            },
            'image/jpeg',
            0.9,
        );
    };

    const handleSubmit = (event: FormEvent) => {
        event.preventDefault();

        form.post(`/admin/tiket/${ticket.id}/selesaikan`, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                resetState();
                onOpenChange(false);
            },
        });
    };

    const progress = form.progress?.percentage ?? 0;
    const errorMessage = clientError ?? form.errors.proof_photo ?? null;

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogContent className="max-h-[90dvh] w-[calc(100vw-2rem)] max-w-lg overflow-y-auto p-0 sm:w-full">
                <form onSubmit={handleSubmit}>
                    <DialogHeader className="border-b border-[#D9E0E8] px-5 py-4">
                        <DialogTitle className="flex items-center gap-2 text-base text-[#172B4D]">
                            <CheckCircle2 className="h-5 w-5 text-[#16A34A]" />
                            Selesaikan Tiket
                        </DialogTitle>
                        <DialogDescription className="text-xs text-[#526174]">
                            {ticket.ticket_number} · {ticket.title}
                        </DialogDescription>
                    </DialogHeader>

                    <div className="space-y-4 px-5 py-4">
                        <div>
                            <p className="mb-2 text-xs font-semibold text-[#172B4D]">
                                Bukti Foto Penyelesaian{' '}
                                <span className="font-normal text-[#526174]">
                                    (opsional)
                                </span>
                            </p>

                            {isCameraActive ? (
                                <div className="space-y-2 rounded-lg border border-[#D9E0E8] bg-[#F8FAFC] p-2">
                                    <div className="relative overflow-hidden rounded-md bg-black">
                                        <video
                                            ref={videoRef}
                                            autoPlay
                                            playsInline
                                            muted
                                            aria-label="Pratinjau kamera"
                                            className="h-56 w-full object-contain"
                                        />
                                        {isCameraStarting && (
                                            <div className="absolute inset-0 flex items-center justify-center gap-2 bg-black/60 text-xs font-medium text-white">
                                                <Loader2 className="h-4 w-4 animate-spin" />
                                                Menyiapkan kamera...
                                            </div>
                                        )}
                                    </div>

                                    {cameraError && (
                                        <p
                                            role="alert"
                                            className="rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-[#B42318]"
                                        >
                                            {cameraError}
                                        </p>
                                    )}

                                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                                        <Button
                                            type="button"
                                            onClick={capturePhoto}
                                            disabled={isCameraStarting}
                                            className="h-11 w-full gap-2 bg-[#16A34A] text-xs text-white hover:bg-[#128a3f]"
                                        >
                                            <Camera className="h-4 w-4" />
                                            Jepret Foto
                                        </Button>
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() =>
                                                setCameraActive(false)
                                            }
                                            className="h-11 w-full gap-2 border-[#D9E0E8] text-xs"
                                        >
                                            <X className="h-4 w-4" />
                                            Batal
                                        </Button>
                                    </div>
                                </div>
                            ) : (
                                <>
                                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={handleCameraClick}
                                            className="h-11 w-full gap-2 border-[#D9E0E8] text-xs"
                                        >
                                            <Camera className="h-4 w-4 text-[#174A8B]" />
                                            Ambil Foto
                                        </Button>
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() =>
                                                fileInputRef.current?.click()
                                            }
                                            className="h-11 w-full gap-2 border-[#D9E0E8] text-xs"
                                        >
                                            <ImagePlus className="h-4 w-4 text-[#174A8B]" />
                                            Pilih dari Galeri/File
                                        </Button>
                                    </div>

                                    <input
                                        ref={cameraInputRef}
                                        type="file"
                                        accept="image/*"
                                        capture="environment"
                                        onChange={handleFileChange}
                                        className="hidden"
                                    />
                                    <input
                                        ref={fileInputRef}
                                        type="file"
                                        accept="image/jpeg,image/png,image/webp"
                                        onChange={handleFileChange}
                                        className="hidden"
                                    />

                                    <p className="mt-2 text-[11px] text-[#526174]">
                                        Opsional. JPG, JPEG, PNG, atau WebP.
                                        Maksimal 5 MB. Pada laptop, Ambil Foto
                                        membuka kamera (butuh izin browser);
                                        jika kamera tidak tersedia, gunakan
                                        Pilih dari Galeri/File.
                                    </p>
                                </>
                            )}
                        </div>

                        {previewUrl && file && (
                            <div className="overflow-hidden rounded-lg border border-[#D9E0E8]">
                                <div className="relative bg-gray-50">
                                    <img
                                        src={previewUrl}
                                        alt="Pratinjau bukti foto"
                                        className="mx-auto max-h-56 w-auto object-contain"
                                    />
                                    <button
                                        type="button"
                                        onClick={() => {
                                            if (previewUrl) {
                                                URL.revokeObjectURL(previewUrl);
                                            }
                                            setPreviewUrl(null);
                                            setFile(null);
                                            form.setData('proof_photo', null);
                                            if (fileInputRef.current) {
                                                fileInputRef.current.value = '';
                                            }
                                            if (cameraInputRef.current) {
                                                cameraInputRef.current.value =
                                                    '';
                                            }
                                        }}
                                        aria-label="Hapus foto"
                                        className="absolute top-2 right-2 rounded-full bg-white/90 p-1.5 text-[#B42318] shadow transition-colors hover:bg-white"
                                    >
                                        <X className="h-4 w-4" />
                                    </button>
                                </div>
                                <div className="flex items-center justify-between gap-2 border-t border-[#D9E0E8] px-3 py-2 text-[11px] text-[#526174]">
                                    <span className="truncate">
                                        {file.name}
                                    </span>
                                    <span className="shrink-0 font-medium">
                                        {(file.size / 1024 / 1024).toFixed(2)}{' '}
                                        MB
                                    </span>
                                </div>
                            </div>
                        )}

                        {errorMessage && (
                            <p
                                role="alert"
                                className="rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-[#B42318]"
                            >
                                {errorMessage}
                            </p>
                        )}

                        <div>
                            <label
                                htmlFor="resolution-notes"
                                className="mb-1.5 block text-xs font-semibold text-[#172B4D]"
                            >
                                Solusi / Ringkasan Penanganan{' '}
                                <span className="font-normal text-[#526174]">
                                    (opsional)
                                </span>
                            </label>
                            <textarea
                                id="resolution-notes"
                                rows={3}
                                value={form.data.resolution_notes}
                                onChange={(event) =>
                                    form.setData(
                                        'resolution_notes',
                                        event.target.value,
                                    )
                                }
                                placeholder="Jelaskan tindakan yang dilakukan..."
                                className="w-full resize-y rounded-lg border border-[#D9E0E8] px-3 py-2 text-sm text-[#172B4D] placeholder:text-[#8A97A8] focus:border-[#174A8B] focus:ring-2 focus:ring-[#174A8B]/20 focus:outline-none"
                            />
                            {form.errors.resolution_notes && (
                                <p className="mt-1 text-xs text-[#B42318]">
                                    {form.errors.resolution_notes}
                                </p>
                            )}
                        </div>

                        {form.processing && progress > 0 && (
                            <div>
                                <div className="mb-1 flex items-center justify-between text-[11px] text-[#526174]">
                                    <span>Mengunggah foto...</span>
                                    <span>{Math.round(progress)}%</span>
                                </div>
                                <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                    <div
                                        className="h-2 rounded-full bg-[#174A8B] transition-all"
                                        style={{ width: `${progress}%` }}
                                    />
                                </div>
                            </div>
                        )}
                    </div>

                    <DialogFooter className="border-t border-[#D9E0E8] px-5 py-4 sm:justify-end">
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => handleOpenChange(false)}
                            disabled={form.processing}
                            className="h-11 border-[#D9E0E8] text-xs"
                        >
                            Batal
                        </Button>
                        <Button
                            type="submit"
                            disabled={form.processing}
                            className="h-11 gap-2 bg-[#16A34A] text-xs text-white hover:bg-[#128a3f]"
                        >
                            {form.processing ? (
                                <Loader2 className="h-4 w-4 animate-spin" />
                            ) : (
                                <Upload className="h-4 w-4" />
                            )}
                            <span>
                                {form.processing
                                    ? 'Menyelesaikan...'
                                    : 'Selesaikan Tiket'}
                            </span>
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
