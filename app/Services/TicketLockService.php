<?php

namespace App\Services;

use App\Models\Ticket;
use App\Models\User;

class TicketLockService
{
    /**
     * Durasi lock dalam menit.
     */
    public function lockMinutes(): int
    {
        return (int) config('tickets.lock_minutes', 30);
    }

    /**
     * Cek apakah status tiket sudah terminal (Resolved/Closed).
     */
    public function isTerminal(Ticket $ticket): bool
    {
        return $ticket->status?->isResolvedStatus() ?? false;
    }

    /**
     * Cek apakah tiket sedang dipegang PIC lain dan lock masih aktif.
     */
    public function isLockActive(Ticket $ticket): bool
    {
        return $ticket->pic_id !== null
            && $ticket->lock_expires_at !== null
            && ! $ticket->lock_expires_at->isPast()
            && ! $this->isTerminal($ticket);
    }

    /**
     * Cek apakah lock sudah kedaluwarsa. Tiket tanpa PIC atau tanpa data lock
     * dianggap tidak terkunci (dapat diklaim).
     */
    public function isLockExpired(Ticket $ticket): bool
    {
        if ($ticket->pic_id === null || $ticket->lock_expires_at === null) {
            return true;
        }

        return $ticket->lock_expires_at->isPast();
    }

    /**
     * Cek apakah pengguna adalah PIC tiket saat ini.
     */
    public function isPic(Ticket $ticket, User $user): bool
    {
        return $ticket->pic_id !== null && (int) $ticket->pic_id === $user->id;
    }

    /**
     * Cek apakah pengguna berperan sebagai petugas IT yang boleh menangani tiket.
     */
    public function isTicketStaff(User $user): bool
    {
        return $user->hasApplicationRole(['Superadmin', 'IT Staff']);
    }

    /**
     * Cek apakah pengguna dapat membuka form pembaruan tiket.
     *
     * Lock yang masih aktif menutup form untuk semua peran, termasuk
     * Superadmin. Superadmin harus melepas lock lewat aksi Ambil Alih agar
     * perubahan pada tiket yang sedang dipegang petugas lain tetap eksplisit
     * dan tercatat di riwayat.
     */
    public function canEdit(Ticket $ticket, User $user): bool
    {
        if (! $this->isTicketStaff($user)) {
            return false;
        }

        if ($this->isPic($ticket, $user)) {
            return true;
        }

        if ($this->isLockActive($ticket)) {
            return false;
        }

        if ($user->hasApplicationRole('Superadmin')) {
            return true;
        }

        return ! $this->isTerminal($ticket);
    }

    /**
     * Cek apakah pengguna dapat mengambil alih tiket yang lock-nya kedaluwarsa.
     */
    public function canTakeOver(Ticket $ticket, User $user): bool
    {
        return $this->isTicketStaff($user)
            && ! $user->hasApplicationRole('Superadmin')
            && ! $this->isTerminal($ticket)
            && $ticket->pic_id !== null
            && ! $this->isPic($ticket, $user)
            && $this->isLockExpired($ticket);
    }

    /**
     * Superadmin dapat melepas lock milik PIC lain yang masih aktif.
     */
    public function canForceTakeOver(Ticket $ticket, User $user): bool
    {
        return $user->hasApplicationRole('Superadmin')
            && $this->isLockActive($ticket)
            && ! $this->isPic($ticket, $user);
    }

    /**
     * Alasan penolakan pembaruan tiket, atau null jika diizinkan.
     *
     * Aturan:
     * - Selain Superadmin hanya boleh menugaskan dirinya sendiri sebagai PIC.
     * - Selain Superadmin tidak boleh melepas PIC yang sudah ada.
     * - Lock yang masih aktif menolak semua peran selain PIC, termasuk
     *   Superadmin. Superadmin harus melepas lock lewat aksi Ambil Alih.
     * - Superadmin selalu boleh setelah lock dilepas atau kedaluwarsa.
     * - PIC saat ini selalu boleh dan lock-nya diperpanjang.
     * - Lock kedaluwarsa: petugas lain wajib mengambil alih (PIC = dirinya).
     * - Tiket terminal hanya boleh diubah PIC atau Superadmin.
     */
    public function updateDenialReason(Ticket $ticket, User $user, ?int $newPicId): ?string
    {
        if (! $this->isTicketStaff($user)) {
            return 'Anda tidak memiliki izin untuk memperbarui tiket.';
        }

        $isSuperadmin = $user->hasApplicationRole('Superadmin');

        if (! $isSuperadmin && $newPicId !== null && $newPicId !== $user->id) {
            return 'Anda hanya dapat menugaskan diri sendiri sebagai PIC.';
        }

        if ($this->isLockActive($ticket) && ! $this->isPic($ticket, $user)) {
            $name = $ticket->pic?->name ?? 'petugas lain';
            $expires = $ticket->lock_expires_at?->format('d M Y, H:i') ?? '-';

            return $isSuperadmin
                ? "Tiket sedang ditangani oleh {$name} hingga {$expires}. Ambil alih tiket terlebih dahulu untuk melanjutkan."
                : "Tiket sedang ditangani oleh {$name} hingga {$expires}.";
        }

        if ($isSuperadmin) {
            return null;
        }

        if ($this->isTerminal($ticket)) {
            return $this->isPic($ticket, $user)
                ? $this->denyUnassign($ticket, $newPicId)
                : 'Tiket sudah selesai dan hanya dapat diperbarui oleh PIC atau Superadmin.';
        }

        if ($ticket->pic_id === null || $this->isPic($ticket, $user)) {
            return $this->denyUnassign($ticket, $newPicId);
        }

        if (! $this->isLockExpired($ticket)) {
            $name = $ticket->pic->name;
            $expires = $ticket->lock_expires_at?->format('d M Y, H:i') ?? '-';

            return "Tiket sedang ditangani oleh {$name} hingga {$expires}.";
        }

        if ($newPicId !== $user->id) {
            return 'Masa penanganan PIC sebelumnya telah berakhir. Ambil alih tiket terlebih dahulu untuk melanjutkan.';
        }

        return null;
    }

    /**
     * Cegah petugas selain Superadmin melepas PIC yang sudah ditugaskan.
     */
    private function denyUnassign(Ticket $ticket, ?int $newPicId): ?string
    {
        if ($newPicId === null && $ticket->pic_id !== null) {
            return 'Anda tidak dapat melepas PIC. Hanya Superadmin yang dapat menghapus penugasan.';
        }

        return null;
    }

    /**
     * Tetapkan PIC baru beserta masa lock-nya.
     */
    public function assign(Ticket $ticket, ?int $picId): void
    {
        if ($picId === null) {
            $ticket->locked_at = null;
            $ticket->lock_expires_at = null;

            return;
        }

        $ticket->locked_at = now();
        $ticket->lock_expires_at = now()->addMinutes($this->lockMinutes());
    }

    /**
     * Perpanjang lock milik PIC yang sedang menyimpan pembaruan.
     */
    public function touch(Ticket $ticket): void
    {
        if ($ticket->pic_id === null) {
            return;
        }

        if ($ticket->locked_at === null) {
            $ticket->locked_at = now();
        }

        $ticket->lock_expires_at = now()->addMinutes($this->lockMinutes());
    }

    /**
     * Lepas lock tanpa mengubah PIC tiket.
     *
     * Dipakai saat Superadmin mengambil alih tiket yang masih dipegang
     * petugas lain. PIC tetap tercatat agar kepemilikan tiket tidak berubah
     * hanya karena override.
     */
    public function releaseLock(Ticket $ticket): void
    {
        $ticket->locked_at = null;
        $ticket->lock_expires_at = null;
    }

    /**
     * Data lock untuk dikirim ke frontend.
     *
     * @return array<string, mixed>
     */
    public function payload(Ticket $ticket, User $user): array
    {
        $ticket->loadMissing('pic');

        return [
            'is_locked' => $this->isLockActive($ticket),
            'is_expired' => $ticket->lock_expires_at !== null && $this->isLockExpired($ticket),
            'is_terminal' => $this->isTerminal($ticket),
            'is_owner' => $this->isPic($ticket, $user),
            'locked_by' => $ticket->pic ? [
                'id' => $ticket->pic->id,
                'name' => $ticket->pic->name,
            ] : null,
            'locked_at' => $ticket->locked_at?->format('d M Y, H:i'),
            'expires_at' => $ticket->lock_expires_at?->format('d M Y, H:i'),
            'can_edit' => $this->canEdit($ticket, $user),
            'can_take_over' => $this->canTakeOver($ticket, $user),
            'can_force_take_over' => $this->canForceTakeOver($ticket, $user),
            'lock_minutes' => $this->lockMinutes(),
        ];
    }
}
