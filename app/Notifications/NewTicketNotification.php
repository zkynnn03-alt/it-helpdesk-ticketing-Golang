<?php

namespace App\Notifications;

use Illuminate\Bus\Queueable;
use Illuminate\Notifications\Notification;

class NewTicketNotification extends Notification
{
    use Queueable;

    /**
     * Create a new notification instance.
     */
    public function __construct(
        public string $ticketNumber,
        public string $title,
        public string $reporterName,
        public int $ticketId,
    ) {}

    /**
     * Get the notification's delivery channels.
     *
     * @return array<int, string>
     */
    public function via(object $notifiable): array
    {
        return ['database'];
    }

    /**
     * Get the array representation of the notification.
     *
     * @return array<string, mixed>
     */
    public function toArray(object $notifiable): array
    {
        return [
            'ticket_id' => $this->ticketId,
            'ticket_number' => $this->ticketNumber,
            'title' => $this->title,
            'reporter_name' => $this->reporterName,
            'action' => 'new_ticket',
            'message' => "Tiket baru {$this->ticketNumber} dari {$this->reporterName}: {$this->title}",
            'url' => "/admin/tiket/{$this->ticketId}",
        ];
    }
}
