<?php

return [

    /*
    |--------------------------------------------------------------------------
    | Ticket Lock Duration (minutes)
    |--------------------------------------------------------------------------
    |
    | Jumlah menit sebuah tiket tetap dikunci untuk PIC setelah pembaruan
    | terakhirnya. Setelah lock kedaluwarsa, petugas IT lain dapat mengambil
    | alih tiket tersebut.
    |
    */

    'lock_minutes' => (int) env('TICKET_LOCK_MINUTES', 30),

    /*
    |--------------------------------------------------------------------------
    | Bukti Foto Penyelesaian
    |--------------------------------------------------------------------------
    |
    | Disk privat dan batas ukuran file bukti foto penyelesaian tiket.
    |
    */

    'proof_disk' => env('TICKET_PROOF_DISK', 'local'),

    'proof_max_kb' => (int) env('TICKET_PROOF_MAX_KB', 5120),

];
