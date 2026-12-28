# Rencana Implementasi — IT Helpdesk Ticketing

> **Arsitektur saat ini:** hybrid Go HTTP API + Laravel 13/Inertia.js v3 + React 19 + Tailwind CSS v4 + MySQL  
> **Target:** Go menjadi seluruh backend; Laravel tetap menyajikan frontend. Skema database yang ada, alur, aturan bisnis, dan tampilan dipertahankan.

**Dokumen acuan produk:** [PRD.md](PRD.md) · [design-brief-helpdesk.md](design-brief-helpdesk.md)

---

## Tujuan dan Batasan

Rencana ini mencatat migrasi penuh tanggung jawab backend aplikasi dari Laravel ke Go. Repository sudah memakai Go untuk jalur utama autentikasi, API, persistence dan operasi domain, tetapi masih menyimpan bridge Laravel, fallback Eloquent, dan beberapa efek samping yang perlu ditutup sebelum backend dapat disebut sepenuhnya Go.

Arsitektur yang dituju:

- **Go** menjadi pemilik API aplikasi, autentikasi/sesi, otorisasi yang otoritatif, validasi bisnis, seluruh operasi dan akses database, notifikasi, audit log, serta penyimpanan/penyajian file.
- **Laravel** tetap dipakai sebagai host web dan adapter presentasi: route URL yang ada, rendering Inertia/React, aset, serta pemetaan respons Go menjadi redirect/flash/error untuk UX yang sama. Laravel tidak menjadi sumber kebenaran identitas, permission, aturan domain, atau data aplikasi.
- **Frontend** dapat disesuaikan pada adapter/API calls dan pengambilan props dinamis agar terhubung ke Go; tampilan dan pengalaman pengguna tidak berubah.
- **Database** dan data yang sudah ada tetap digunakan. Go mengadopsi schema yang ada; tidak menambah atau mengubah tabel/kolom dalam migrasi ini.

Hal-hal yang **tidak berubah**:

- Urutan dan pengalaman alur Guest G-01–G-05 serta Superadmin A-01–A-09.
- Route web, halaman Inertia, validasi yang dilihat pengguna, aturan status tiket, dan kriteria penerimaan produk.
- Skema database yang sedang digunakan. Go menggunakan skema MySQL yang ada dan tidak menjalankan migrasi skema.
- Batas informasi yang boleh dilihat Guest dan perlindungan route admin.

Pekerjaan tersisa mencakup audit dan penutupan query/persistence fallback Laravel, pemindahan email reset dan pembatasan request ke backend Go, verifikasi efek samping domain, integrasi frontend, pengujian paritas, serta cutover bertahap. Jangan hapus route atau fallback sebelum pengganti Go teruji dan prosedur cutover disepakati.

---

## Arsitektur Saat Ini dan Target

```mermaid
flowchart LR
    Browser[Browser — React / Inertia]
    Laravel[Laravel — web routes, Inertia host, adapter]
    Go[Go — target backend: API, auth, permission, domain, mail, files]
    MySQL[(MySQL — skema yang digunakan aplikasi)]
    Files[Private proof files]
    Mail[Mail transport]

    Browser -->|halaman dan form web yang dipertahankan| Laravel
    Laravel -->|adapter API dan sesi Go| Go
    Go --> MySQL
    Go --> Files
    Go --> Mail
```

Diagram menggambarkan target setelah cutover. Saat ini Laravel masih menyimpan jalur fallback yang mengakses database/file; email reset juga masih dikirim Laravel. Route web dan render Inertia tetap melalui Laravel sesuai batas frontend yang diminta.

### Pembagian tanggung jawab

| Area | Pemilik saat ini | Catatan |
|---|---|---|
| Route halaman, shell Inertia/React, aset | Laravel (dipertahankan) | Route URL dan render halaman tetap di Laravel. Request data/aksi diteruskan ke Go melalui adapter; jangan tempatkan aturan bisnis baru di controller web. |
| Login, sesi, identitas, role dan permission | Go untuk login, sesi, validasi sesi, CRUD user/role, dan otorisasi API; Laravel masih memvalidasi sesi Go untuk membangun konteks request dan menjaga akses halaman | Go adalah otoritas; pemeriksaan permission Laravel hanya guard/bridge untuk route Inertia. Token/API key service-to-service bukan identitas pengguna. Reset password disimpan Go, tetapi pengiriman email masih Laravel. |
| Validasi input bisnis dan aksi aplikasi | Go pada jalur utama; fallback Laravel masih ada pada controller tiket/master/dashboard/laporan | Laravel boleh memvalidasi bentuk agar error field UX tetap kompatibel, tetapi Go harus mengulang validasi otoritatif sebelum aksi/persistence. |
| Data tiket Guest/admin, master data, dashboard/laporan | Go pada jalur aktif utama | Guest create/status/search dan operasi tiket/admin tersedia di Go. Dashboard, laporan, master data memakai toggle Go secara default, tetapi jalur Eloquent fallback masih tertanam di controller. |
| Guest ticket listing lama | Laravel pada `GuestTicketController::index` | Tidak ditemukan route web yang menunjuk ke controller ini; verifikasi apakah dead code atau route terlewat sebelum menghapus/memigrasikan. |
| Buat tiket admin dan detail admin | Go pada jalur utama; Laravel masih memiliki implementasi fallback tiket | Go memvalidasi dan menyimpan create/update/take-over/reopen/resolve/delete. Audit fallback untuk memastikan tidak ada dua pemilik data saat toggle berubah. |
| Notifikasi dan activity log | Go mencatat aksi yang sudah dipindahkan, mengelola notifikasi, dan menerbitkan broadcast tiket Guest/admin; Laravel masih memiliki observers/notifications untuk fallback dan email reset | Inventaris efek samping per aksi, pastikan setiap aksi aktif mencatat tepat satu audit/history/notification/event. Pindahkan email reset; jangan melakukan dispatch ganda. |
| Penyimpanan/penyajian bukti foto privat | Go pada jalur tiket aktif; Laravel masih memiliki proxy/fallback storage | Go menyimpan metadata/file privat dan memeriksa otorisasi. Samakan root storage lokal dan uji kegagalan/cleanup. |
| Akses database aplikasi | Go pada jalur utama; Laravel masih memiliki query/persistence fallback dan helper berakses DB | Target: hanya Go mengakses database aplikasi saat runtime. Audit controllers, observers, providers, support/services dan command sebelum menutup akses Laravel. |
| Schema dan data database | Tidak berubah | Go mengadopsi schema MySQL yang ada; tidak menjalankan migration schema. |

### Struktur kode terkait

```text
backend/
├── cmd/server/main.go                 # Wiring DB, sesi, storage, publisher, dan HTTP server
├── internal/
│   ├── auth/                          # Store sesi Go
│   ├── broadcast/                     # Publisher driver realtime
│   ├── delivery/http/                 # Router/handlers, auth, kontrak input, upload, tests
│   ├── repository/                    # Query MySQL, transaksi, persistence dan validasi domain
│   └── usecase/                       # Saat ini hanya doc.go; layer usecase belum berisi implementasi
├── pkg/config/config.go               # Konfigurasi server, DB, auth dan broadcast
├── .env.example
└── go.mod

routes/
└── web.php                            # URL web/Inertia dan adapter route yang dipertahankan

app/
├── Http/Controllers/                  # Inertia adapters; masih mencakup fallback Eloquent
├── Http/Middleware/                   # GoSessionContext + guard akses route dan Inertia
├── Models/                            # Model Laravel; masih dipakai jalur fallback/observer
├── Observers/                         # Efek samping Eloquent; relevan untuk fallback, audit duplikasi
├── Providers/                         # Gate, observer, password policy, tampilan Fortify
├── Services/
│   ├── GoHelpdeskApi.php              # Adapter HTTP Laravel -> Go
│   ├── TicketLockService.php          # Periksa pemakaian: fallback/legacy
│   ├── TicketNumberGenerator.php      # Periksa pemakaian: generator Laravel legacy
│   └── TicketProofStorage.php         # Fallback/proxy storage Laravel
└── Support/                           # Workflow/status/colors; audit helper DB dan pemakaian aktif

resources/js/                          # Halaman/komponen React-Inertia yang dipertahankan
```

Catatan struktur: jangan menambah abstraksi `usecase` hanya demi diagram. Isi layer itu jika ekstraksi aturan domain dari handler/repository memberi batas yang nyata; selain itu pertahankan pola yang sudah digunakan dan dokumentasikan keputusan.

---

## Cakupan API Go yang Sudah Terhubung

Rute berikut tersedia pada `/api/v1` di `backend/internal/delivery/http/router.go`. Ini adalah status integrasi yang terlihat di repository, bukan klaim bahwa seluruh aplikasi telah berpindah dari Laravel.

| Area | Operasi Go yang tersedia |
|---|---|
| Operasional | `GET /health` |
| Autentikasi web (bridge awal) | `POST /auth/login`, `GET /auth/session`, `POST /auth/logout`, `POST /auth/password-reset/request`, `POST /auth/password-reset/reset`; sesi Go server-side berbasis file, token dan perubahan password dikelola Go, pengiriman email reset masih dijembatani Laravel |
| Guest | `GET /categories`, `POST /tickets`, `GET /tickets` (pencarian), `GET /tickets/{ticketNumber}`, `GET /tickets/{ticketNumber}/receipt` |
| Dashboard | `GET /admin/dashboard` |
| Laporan | `GET /admin/reports`, `GET /admin/reports/export` |
| Activity log | `GET /admin/activity-logs` dengan filter dan pagination |
| Pengguna | `GET/POST /admin/users`, `GET/PUT/DELETE /admin/users/{id}`, `GET /admin/users/role-options`; CRUD dan pilihan role diteruskan ke Go |
| Role | `GET/POST /admin/roles`, `GET/PUT/DELETE /admin/roles/{id}`, `GET /admin/roles/permission-options`; CRUD dan permission diteruskan ke Go |
| Permission | `GET /admin/permissions` dengan pagination; daftar izin dan opsi permission role dibaca dari Go |
| Notifikasi | `GET /admin/notifications`, `GET /admin/notifications/unread-count`, `PATCH /admin/notifications/{id}/read`, `PATCH /admin/notifications/read-all` |
| Master data | `GET/POST /admin/master/{resource}`, `PUT/DELETE /admin/master/{resource}/{id}`; resource mencakup kategori, prioritas, status, dan departemen |
| Tiket admin | `GET /admin/tickets`, `/admin/tickets/options`, `/admin/tickets/{ticketID}`, `POST /admin/tickets`, `PUT /admin/tickets/{ticketID}`, serta operasi take-over, reopen, resolve, dan delete |

Endpoint admin internal dipanggil melalui adapter Laravel dengan `GO_BACKEND_API_KEY` dan cookie sesi pengguna Go. Go memeriksa API key untuk trust antarlayanan serta sesi/permission pengguna untuk otorisasi; API key saja tidak cukup. Endpoint publik Guest tidak menggunakan API key dan perlu memiliki rate limit di Go agar tidak dapat dilewati dengan memanggil API secara langsung.
Pada jalur Go, controller Laravel meneruskan input dan konteks aktor lalu menerjemahkan respons ke UX Inertia. Go melakukan pemeriksaan otoritatif dan persistence serta menerbitkan event tiket Guest/admin ke driver yang dikonfigurasi (`pusher`, `reverb`, `ably`, `redis`, `log`, atau `null`) pada channel privat. Implementasi fallback masih tersedia pada beberapa controller dan hanya boleh digunakan sebagai rollback terkendali, bukan pemilik data aktif kedua.

### Bagian yang masih berada di Laravel dan harus dimigrasikan

- **Email reset password:** Go menerbitkan, membatasi, memvalidasi, dan mengonsumsi token; `GoPasswordResetController` masih meminta Laravel Notification mengirim email. Pindahkan pengiriman ke backend Go dengan URL reset yang tetap menuju halaman web Laravel dan respons publik generik untuk email dikenal/tidak dikenal. Tentukan transport Go dari konfigurasi mail yang sudah dipakai deployment; jangan memindahkan credential ke browser.
- **Jalur fallback database Laravel:** `DashboardController` (dashboard), `ReportController` (laporan/CSV), controller kategori/prioritas/status/departemen (master data), dan `Admin\TicketController` masih berisi query/persistence Eloquent sebagai fallback saat toggle Go dimatikan. Toggle dashboard/reports/master data default aktif; cabut implementasi Laravel setelah kontrak dan rollback Go tervalidasi.
- **Operasi Guest yang belum tersambung/berpotensi legacy:** `GuestTicketController::index` menjalankan query Eloquent dan tidak dirujuk route saat ini. Pastikan apakah fitur masih diperlukan; jika iya pindahkan query ke API Go dan pertahankan URL/UX, jika tidak hapus setelah memastikan tidak ada route/consumer tersembunyi.
- **Auth dan route web:** login/logout/reset menggunakan adapter Laravel ke Go. `GoSessionContext`, `RequireGoSession`, `CheckRole`, `CheckPermission`, Gate, dan middleware Inertia masih membentuk lapisan web untuk sesi/permission Go. Pertahankan adapter yang diperlukan untuk halaman, tetapi jangan biarkan guard/permission Laravel atau autentikasi Laravel-only menjadi sumber kebenaran API.
- **Komponen/helper Laravel berakses database:** audit `AppServiceProvider`/Eloquent observers, `TicketNumberGenerator`, `TicketStatusNormalizer`, `StatusWorkflow`, `AppearanceColors`, `TicketLockService`, `TicketProofStorage`, model scopes/casts, command dan seeder. Bedakan fallback/runtime aktif dari helper legacy atau proses setup satu kali; migrasikan hanya operasi runtime produk dan jangan menjalankan normalisasi data sebagai efek boot web.
- **Efek samping domain:** cocokkan seluruh aksi tiket, master data, user/role, notifikasi dan reset password terhadap satu history/activity log/notification/broadcast. Pastikan observer Laravel tidak membuat audit/event tambahan pada fallback atau jalur transisi.
- **Pembatasan dan kontrak API:** rate limit endpoint publik harus ditegakkan Go (bukan hanya middleware Laravel), batas ukuran/timeout harus eksplisit, dan seluruh error Go harus dipetakan Laravel tanpa success-shaped fallback.
- **Permission CRUD:** UI saat ini hanya menyediakan daftar permission dan pilihan permission role; tidak perlu menambah CRUD permission kecuali kebutuhan produk berubah.

Endpoint Guest create/receipt/status/pencarian dan jalur tiket admin tersedia melalui Go. Halaman tetap dirender Laravel/Inertia; keberadaan controller/route Laravel tidak dengan sendirinya berarti aturan bisnis masih Laravel, tetapi fallback Eloquent, efek samping, dan helper DB harus ditutup atau diklasifikasikan sebagai tooling non-runtime sebelum migrasi dinyatakan selesai.

---

## Alur Produk yang Dipertahankan

### Guest (tanpa login)

| ID | Halaman/aksi | Hasil yang diharapkan |
|---|---|---|
| G-01 | Beranda | Guest memilih “Buat Tiket” atau “Cek Status”. |
| G-02 | Form buat tiket | Guest mengisi informasi pelapor dan kendala; unggah file tidak tersedia pada form Guest. |
| G-03 | Tiket berhasil | Nomor tiket unik ditampilkan, dapat disalin, dan dapat digunakan untuk cek status. |
| G-04 | Cek status | Guest memasukkan nomor tiket dan mencari tiket secara case-insensitive. |
| G-05 | Detail status | Guest melihat informasi publik yang aman, tanpa catatan internal atau data sensitif. |

### Superadmin

| ID | Halaman/aksi | Hasil yang diharapkan |
|---|---|---|
| A-01 | Login | Superadmin login melalui form web yang membuat sesi Go; tampilan dan alur halaman tetap. |
| A-02 | Dashboard | Superadmin melihat ringkasan tiket dan tiket yang memerlukan perhatian. |
| A-03 | Daftar tiket | Superadmin mencari dan memfilter tiket. |
| A-04 | Detail tiket | Superadmin melihat detail dan riwayat perubahan sesuai hak akses. |
| A-05 | Buat tiket atas nama | Superadmin mencatat laporan karyawan melalui form web yang ada. |
| A-06 | Penanganan tiket | Superadmin memperbarui prioritas, PIC, status, dan catatan sesuai aturan yang ada. |
| A-07 | Master data | Superadmin mengelola kategori, prioritas, dan status; data departemen yang sudah ada juga tetap didukung. |
| A-08 | Laporan | Superadmin melihat ringkasan laporan dan ekspor yang tersedia. |
| A-09 | Riwayat | Perubahan penting tetap dapat ditelusuri dengan aktor dan waktu. |

### Alur status tiket

Pertahankan alur status yang telah ditetapkan. Operasi reopen yang sudah tersedia merupakan aksi admin pada tiket selesai dan tidak mengubah urutan halaman atau aturan transisi produk lainnya.

```mermaid
stateDiagram-v2
    [*] --> Open : Tiket dibuat
    Open --> Assigned : Superadmin tetapkan PIC
    Assigned --> InProgress : Penanganan dimulai
    InProgress --> Waiting : Menunggu info/perangkat/vendor
    Waiting --> InProgress : Informasi tersedia
    InProgress --> Resolved : Penanganan selesai
    Resolved --> Closed : Konfirmasi penutupan
    Assigned --> InProgress
    Open --> InProgress : Skip assign
```

Aturan penutupan, isi riwayat, siapa yang boleh melihat PIC, dan pemisahan catatan internal/resolusi mengikuti keputusan produk yang sudah ada. Migrasi backend tidak boleh melonggarkan aturan atau mengekspos data baru.

---

## Rencana Pengerjaan Setelah Penambahan Go

Status di bawah menunjukkan area kerja berdasarkan struktur dan integrasi yang terlihat saat rencana ini diperbarui. Tinjau status kembali saat pekerjaan atau konfigurasi backend berubah.

### Urutan migrasi tersisa

1. **Inventaris runtime vs fallback/legacy:** petakan route/controller, toggle, query Eloquent, observers, event, helper dan command. Konfirmasi apakah listing lama Guest masih fitur yang harus dipertahankan; jangan menghapus code yang belum dipastikan tidak dipakai.
2. **Tutup celah fitur backend:** pindahkan email reset dan rate limit API publik ke Go; pastikan contract API, pesan error, serta transport mail cocok dengan deployment saat ini.
3. **Cutover tanpa dua pemilik data:** uji dashboard, laporan, master data, tiket, user/role, notifikasi dan bukti melalui Go. Setelah parity dan rollback plan diverifikasi, hapus fallback Eloquent per area.
4. **Bersihkan tanggung jawab Laravel:** pertahankan route/render Inertia dan adapter saja; hilangkan query/persistence runtime, domain workflow dan efek samping Laravel yang tersisa. Audit helper/observer serta proses normalisasi terpisah sebelum memutuskan migrasi/penghapusan.
5. **Verifikasi akhir dan operasional:** jalankan tes unit/feature, end-to-end Go aktif, direct API/rate-limit/security checks, uji kegagalan dependency, lalu dokumentasikan deployment Go sebagai backend wajib.

### Phase 1 — Menstabilkan kontrak API dan integrasi yang sudah ada

- [x] Router Go terpisah dan konfigurasi server tersedia.
- [x] Repository Go terhubung ke MySQL dengan skema yang ada.
- [x] API Guest untuk kategori, pembuatan tiket, receipt sukses, pencarian, dan status tersedia serta controller Inertia Guest menggunakan API Go.
- [x] Endpoint admin untuk dashboard, laporan, master data, daftar, dan operasi tiket tersedia.
- [x] `GoHelpdeskApi` menjadi adapter Laravel ke API Go; toggle menyediakan fallback Laravel untuk sejumlah area admin.
- [x] Endpoint Go login/session/logout terhubung ke form login dan tombol logout web; halaman admin tidak menerima sesi Laravel-only.
- [x] Endpoint Go untuk opsi form, pembuatan tiket atas nama karyawan, daftar/opsi filter, dan detail admin; halaman create/detail/list Inertia menggunakan API Go.
- [x] Endpoint internal Go untuk daftar dan filter activity log; halaman Inertia tidak lagi melakukan query activity log atau opsi filternya dari Laravel.
- [x] Endpoint Go untuk daftar notifikasi per pengguna, jumlah belum dibaca, tandai satu dibaca, dan tandai semua dibaca; controller dan middleware Laravel memakai adapter Go.
- [x] Dokumentasikan kontrak request/response dan pemetaan error Go ke validasi/notifikasi web untuk seluruh endpoint yang dipakai.
- [x] Inventaris setiap toggle (`admin_ticket_updates`, `admin_dashboard`, `admin_reports`, `admin_master_data`) dan tentukan kondisi penghentian fallback/rollback per area.
- [x] Pastikan API key wajib untuk semua operasi admin internal, cookie sesi/permission pengguna ikut diverifikasi Go, dan API key tidak pernah dikirim ke browser/log.

### Phase 2 — Memindahkan seluruh backend yang tersisa ke Go

- [x] Arahkan data form edit, opsi status, dan informasi lock tiket ke detail Go; status yang sudah nonaktif tetap tersedia pada tiket lama.
- [x] Arahkan pembaruan tiket admin ke validasi bisnis dan persistence Go saat toggle Go aktif; pertahankan validasi dan fallback Laravel hanya untuk mode fallback.
- [x] Lengkapi cutover operasi tiket admin saat toggle Go aktif: payload update/reopen divalidasi di Go, operasi memakai ID tanpa route model binding/query Laravel, resolve/bukti berjalan di Go, dan event create/resolve dikirim Go dengan driver broadcast Laravel yang didukung. Sesi web dan rendering tetap melalui Laravel; fallback tetap tersedia saat toggle dimatikan.
- [x] Tambahkan endpoint Go untuk CRUD user/role, opsi role/permission, validasi, persistence transaksional, dan adapter Inertia; tes repository memverifikasi assignment permission, audit, serta rollback transaksi. Parity terhadap MySQL aktual tetap menjadi bagian cutover.
- [x] Pindahkan penerbitan token, validasi kebijakan, dan perubahan password reset ke Go; pengiriman email reset masih melalui Laravel.
- [x] Pindahkan broadcast pembuatan tiket Guest ke Go dengan mempertahankan nama event, channel privat, dan payload notifikasi.
- [x] Pindahkan pengiriman email reset ke Go; pertahankan route email/reset, halaman reset Laravel, URL, pesan generik, throttle, dan konfigurasi mail operasional.
- [x] Audit `TicketController` Laravel dan seluruh controller admin: pisahkan adapter presentasi dari fallback Eloquent untuk update/take-over/resolve/reopen/delete dan operasi lain.
- [x] Setelah parity/cutover terverifikasi, tutup fallback Eloquent dashboard, laporan/CSV, kategori, prioritas, status, dan departemen; hapus toggle terkait hanya setelah rollback plan tidak memerlukannya.
- [x] Putuskan nasib `GuestTicketController::index` yang tidak dirujuk route: migrasikan query ke Go jika halaman masih menjadi kebutuhan, atau hapus setelah memastikan tidak ada consumer.
- [x] Pindahkan rate limit endpoint publik (`POST /api/v1/tickets`, pencarian/status, serta endpoint publik relevan) ke middleware Go; pertahankan batas dan perilaku UX yang ada.
- [x] Audit efek samping per aksi dan pindahkan yang masih berjalan di Laravel; pastikan setiap aksi tidak menghasilkan audit, history, notification, atau broadcast ganda.
- [x] Pindahkan validasi unggahan, penyimpanan, pembacaan privat, dan penghapusan bukti foto ke Go saat mode Go aktif; Laravel mempertahankan URL proxy dan fallback.
- [x] Arahkan halaman/form edit tiket Inertia agar detail, opsi status, lock, serta aksi update menggunakan Go, tanpa mengubah komponen visual atau alur pengguna.
- [x] Pertahankan Laravel sebagai host/render frontend dan adapter; audit `GoSessionContext`, `RequireGoSession`, Gate, middleware permission, observers, model hooks, services/support dan command agar tidak ada sumber autentikasi/aturan/data Laravel di runtime.
- [x] Klasifikasikan `TicketNumberGenerator`, `TicketStatusNormalizer`, dan `StatusWorkflow`: pastikan tidak ada jalur runtime yang memakai implementasi Laravel; jika hanya proses setup/legacy, dokumentasikan atau hapus setelah pemanggil dipastikan. (`TicketStatusNormalizer` & `StatusWorkflow` dipertahankan hanya untuk migration/seeder; `TicketNumberGenerator`, `TicketLockService`, `TicketProofStorage`, dan observers tidak dipanggil saat runtime; `GuestTicketController`, `StoreTicketRequest`, `StoreAdminTicketRequest`, dan `app/Observers` sudah dihapus.)
- [x] Jangan menambah tabel/kolom, status, atau aturan bisnis untuk menyederhanakan migrasi.

### Phase 3 — Konsistensi data, privasi, dan keamanan

- [x] Verifikasi transaksi/atomicity pada pembuatan tiket, nomor unik, perubahan status, dan penulisan riwayat.
- [x] Pastikan validasi dan normalisasi status/kategori/prioritas konsisten di batas Laravel dan Go.
- [x] Pastikan Guest hanya menerima data publik; catatan internal, detail user, dan metadata bukti privat tidak bocor.
- [x] Terapkan pembatasan request pada endpoint publik di Go serta batas input/body/timeouts pada endpoint internal dan publik.
- [x] Pastikan perubahan database tidak dilakukan terpisah oleh dua implementasi untuk satu aksi aktif.
- [x] Pastikan pemeriksaan role/permission dan autentikasi otoritatif seluruh endpoint aplikasi berada di Go; Laravel hanya menerjemahkan konteks sesi untuk halaman web. API key service-to-service bukan pengganti autentikasi pengguna.
- [x] Pastikan Eloquent observers dan fallback tidak mencatat audit/history atau menerbitkan notification/event saat aksi aktif sudah ditangani Go.

### Phase 4 — Pengujian kompatibilitas alur

- [x] Jalankan `go test ./...` dari `backend/` untuk tes handler, repository, dan konfigurasi Go.
- [x] Jalankan tes Pest/Laravel terkait Guest, auth/permission admin, fallback, halaman Inertia, dan penyimpanan bukti foto.
- [x] Uji G-01–G-05 secara end-to-end dengan Go API aktif: kategori, create, receipt, cari, status publik; verifikasi API langsung juga tunduk pada rate limit.
- [x] Uji A-01–A-09 dengan autentikasi dan permission Go, termasuk kasus tidak berwenang.
- [x] Verifikasi status, history, dashboard, laporan, filter, dan master data konsisten antara daftar/detail dan database.
- [x] Uji kondisi API Go tidak tersedia dan respons error; tampilkan kegagalan secara jelas tanpa respons sukses palsu.
- [x] Uji mail reset end-to-end: email terkirim, URL menuju halaman web Laravel yang benar, token sekali pakai/expiry/throttle, dan respons tidak membocorkan keberadaan email.

### Phase 5 — Operasional, deployment, dan dokumentasi

- [ ] Konfigurasikan `backend/.env` secara lokal dan environment variable server tanpa memasukkan credential ke repository. *(Catatan: `backend/.env` lokal sudah dikonfigurasi; environment variable server target deployment menyusul saat deploy.)*
- [x] Samakan `GO_BACKEND_API_KEY` non-kosong antara Laravel dan Go untuk akses admin internal.
- [ ] Konfigurasikan transport mail Go melalui environment/secret manager deployment tanpa memasukkan credential ke repository. *(Catatan: transport SMTP lokal di `backend/.env` sudah teruji E2E; secret manager deployment menyusul saat deploy.)*
- [x] Jalankan Laravel/Vite sebagai frontend host dan Go sebagai backend wajib dengan health check dan graceful shutdown. *(Terverifikasi secara lokal dengan `public/build/manifest.json`, `go run .\cmd\server`, dan `php artisan serve`.)*
- [ ] Pastikan deployment mengirim binary/layanan Go bersama frontend Laravel dan mengatur restart, log, timeout, koneksi database, serta route/proxy API.
- [x] Hapus fallback Laravel dan rahasia service-to-service yang tidak lagi diperlukan hanya setelah cutover dan rollback plan diverifikasi; pertahankan API key bila Laravel masih mem-proxy API internal.
- [x] Perbarui README/operational guide ketika cara menjalankan, konfigurasi, atau cakupan API berubah.

---

## Menjalankan dan Memvalidasi

Jalankan Go dari folder `backend`:

```powershell
Set-Location .\backend
go test ./...
go run .\cmd\server
```

Server membaca konfigurasi dari environment/`backend/.env`, mendengarkan pada `127.0.0.1:6060` secara default, dan menggunakan MySQL yang sama dengan Laravel. Go tidak menjalankan migration schema atau seeder.

Jalankan aplikasi web dari root repository menggunakan Composer/Laravel dan Vite seperti yang telah digunakan sebelumnya:

```powershell
composer install
npm install
php artisan serve
npm run dev
```

Gunakan tes Go dan tes UI/integrasi yang tersedia untuk memvalidasi seluruh perpindahan. Laravel tetap dibutuhkan untuk serving frontend, tetapi operasi aplikasi harus berjalan melalui Go setelah cutover.

---

## Design System dan Aturan UX yang Tidak Berubah

Pertahankan token desain, komponen, label, dan pesan yang sudah digunakan oleh halaman React. Token dasar dari design brief:

| Token | Nilai |
|---|---|
| Primary Navy | `#174A8B` |
| App Background | `#F4F6F9` |
| Surface | `#FFFFFF` |
| Success | `#176B50` |
| Warning | `#8B5700` |
| Danger | `#B42318` |

- Status selalu memiliki label teks, bukan warna saja.
- Form tetap memakai label permanen dan menampilkan error di field terkait.
- Guest hanya menerima informasi tiket publik.
- Tidak ada perubahan navigasi, urutan form, istilah, atau desain sebagai konsekuensi migrasi backend.

---

## Acceptance Criteria Produk (Tetap)

- [ ] AC-01: Guest dapat membuat tiket tanpa login.
- [ ] AC-02: Sistem menghasilkan nomor tiket unik.
- [ ] AC-03: Tiket baru memiliki status awal `Open`.
- [ ] AC-04: Superadmin dapat melihat tiket baru dalam daftar tiket.
- [ ] AC-05: Superadmin dapat membuat tiket atas nama karyawan.
- [ ] AC-06: Superadmin dapat menentukan prioritas dan PIC.
- [ ] AC-07: Superadmin dapat memperbarui status tiket.
- [ ] AC-08: Perubahan penting tercatat dalam riwayat dengan waktu dan aktor.
- [ ] AC-09: Superadmin dapat menambahkan catatan penanganan.
- [ ] AC-10: Guest dapat mengecek status menggunakan nomor tiket.
- [ ] AC-11: Tampilan Guest tidak membocorkan catatan internal.
- [ ] AC-12: Guest tidak dapat mengunggah file.
- [ ] AC-13: Superadmin dapat mencari dan memfilter tiket.
- [ ] AC-14: Tiket tidak dapat ditutup tanpa informasi penyelesaian.
- [ ] AC-15: Dashboard menampilkan ringkasan status, kategori, dan prioritas.
- [ ] AC-16: Data tiket dapat digunakan untuk laporan dasar.

## Keputusan Produk yang Dipertahankan

Keputusan berikut berasal dari rencana sebelumnya dan tidak diubah oleh migrasi backend:

| Keputusan | Ketentuan |
|---|---|
| Kategori | Tujuh kategori awal yang ditetapkan di PRD tetap digunakan. |
| Riwayat tiket | `ticket_histories` termasuk dalam cakupan MVP. |
| PIC | Dipilih dari daftar user yang berwenang sebagai Superadmin/IT Staff. |
| Alur dan batas akses | Guest tanpa login; area admin memerlukan autentikasi/otorisasi web. |

Pertanyaan kebijakan yang belum diputuskan tetap memerlukan konfirmasi pemilik produk/Bagian IT: transisi status yang dilarang, apakah nama PIC boleh tampil untuk Guest, pemisahan catatan internal dan ringkasan pelapor, serta apakah penutupan tiket memerlukan konfirmasi karyawan.
