<?php

namespace App\Services;

use App\Models\Ticket;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;
use RuntimeException;

class TicketProofStorage
{
    /**
     * Disk privat untuk bukti foto. Tidak pernah memakai disk public.
     */
    public function disk(): string
    {
        return (string) config('tickets.proof_disk', 'local');
    }

    /**
     * Simpan file bukti ke disk privat dan kembalikan metadata untuk DB.
     *
     * @return array{disk: string, path: string, original_name: string, mime_type: string, size_bytes: int, checksum: string}
     */
    public function storeFile(Ticket $ticket, UploadedFile $file): array
    {
        $extension = $this->extensionFor($file);
        $path = "ticket-proofs/{$ticket->id}/".Str::uuid()->toString().'.'.$extension;
        $disk = $this->disk();

        $stored = Storage::disk($disk)->put($path, $file->getContent());

        if (! $stored) {
            throw new RuntimeException('Bukti foto gagal disimpan. Silakan coba lagi.');
        }

        $checksum = hash_file('sha256', $file->getRealPath());

        return [
            'disk' => $disk,
            'path' => $path,
            'original_name' => $file->getClientOriginalName(),
            'mime_type' => $file->getMimeType() ?: 'application/octet-stream',
            'size_bytes' => (int) $file->getSize(),
            'checksum' => $checksum !== false ? $checksum : '',
        ];
    }

    /**
     * Hapus file bukti dari disk privat.
     */
    public function deleteFile(string $path, ?string $disk = null): void
    {
        Storage::disk($disk ?? $this->disk())->delete($path);
    }

    private function extensionFor(UploadedFile $file): string
    {
        $extension = strtolower((string) $file->getClientOriginalExtension());

        if (in_array($extension, ['jpg', 'jpeg', 'png', 'webp'], true)) {
            return $extension === 'jpeg' ? 'jpg' : $extension;
        }

        return match ($file->getMimeType()) {
            'image/png' => 'png',
            'image/webp' => 'webp',
            default => 'jpg',
        };
    }
}
