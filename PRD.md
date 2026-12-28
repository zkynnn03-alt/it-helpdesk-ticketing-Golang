# PRD — Web Ticketing IT Helpdesk Internal

**Versi:** Revisi MVP  
**Status:** Draft — perlu validasi mentor/Bagian IT  
**Jenis Sistem:** Aplikasi web internal  
**Target Pengguna:** Guest (Karyawan/Pelapor) dan Superadmin (IT/Manajemen)

---

## 1. Problem Statement

Pelaporan kendala IT di lingkungan kantor dapat dilakukan melalui chat pribadi, telepon, atau komunikasi langsung. Pola ini berisiko membuat riwayat kendala tersebar, status penanganan sulit dipantau, beban kerja tim IT tidak terdokumentasi secara terpusat, serta data kendala sulit digunakan untuk evaluasi.

Web Ticketing IT Helpdesk Internal dirancang sebagai tempat pencatatan dan pemantauan tiket secara terpusat. Sistem tidak harus menggantikan komunikasi langsung, karena petugas IT tetap dapat mencatat laporan yang diterima melalui saluran lain.

Pernyataan masalah di atas merupakan dasar rancangan dan masih perlu divalidasi dengan proses kerja aktual di Bagian IT.

## 2. Target User dan Role

### 2.1 Guest (Karyawan/Pelapor)

Guest dapat menggunakan sistem tanpa login untuk:
- Membuat tiket kendala atau permintaan layanan IT.
- Memilih kategori melalui dropdown.
- Mendapatkan nomor tiket unik.
- Mengecek status tiket menggunakan nomor tiket.

**Batasan keamanan Guest:** Guest tidak dapat mengunggah gambar, dokumen, atau file bukti kerusakan. Informasi awal disampaikan melalui form teks yang terstruktur.

### 2.2 Superadmin (IT/Manajemen)

Superadmin wajib login dan dapat:
- Melihat, mencari, memfilter, serta membuka detail tiket.
- Membuat tiket atas nama karyawan yang melapor melalui chat, telepon, atau komunikasi langsung.
- Menetapkan prioritas, PIC, dan status.
- Menambahkan catatan tindakan dan penyelesaian.
- Melihat dashboard dan laporan dasar.
- Mengelola data referensi kategori, prioritas, dan status sesuai ruang lingkup implementasi.

### 2.3 Batasan Role untuk MVP

MVP hanya memiliki dua jenis akses: Guest dan Superadmin. Login khusus karyawan, riwayat tiket berdasarkan akun karyawan, serta role terpisah seperti Administrator atau Supervisor tidak termasuk dalam cakupan awal.

## 3. Goals dan Non-Goals

### 3.1 Goals

- Memusatkan pencatatan laporan kendala IT.
- Memudahkan karyawan membuat tiket tanpa login.
- Memungkinkan IT mencatat laporan yang diterima secara langsung.
- Memudahkan pemantauan status, penanggung jawab, dan riwayat penanganan.
- Menyediakan data yang dapat digunakan untuk evaluasi layanan IT.

### 3.2 Non-Goals untuk MVP

- Login khusus karyawan dan riwayat tiket per akun karyawan.
- Upload bukti kerusakan oleh Guest.
- Integrasi WhatsApp atau email otomatis.
- Aplikasi mobile native.
- SLA kompleks, AI, atau knowledge base.
- Asset management secara penuh atau otomasi remote troubleshooting.

## 4. User Stories

### 4.1 Guest

- Sebagai karyawan, saya ingin membuat tiket tanpa login agar pelaporan lebih praktis.
- Sebagai karyawan, saya ingin memilih kategori kendala melalui dropdown agar laporan terklasifikasi.
- Sebagai karyawan, saya ingin mendapatkan nomor tiket agar bisa mengecek status penanganannya.
- Sebagai karyawan, saya ingin menjelaskan kendala melalui form agar IT memperoleh informasi awal yang cukup.

### 4.2 Superadmin

- Sebagai petugas IT, saya ingin membuat tiket atas nama karyawan agar laporan dari komunikasi langsung tetap terdokumentasi.
- Sebagai petugas IT, saya ingin mengatur prioritas, PIC, dan status agar penanganan terorganisasi.
- Sebagai petugas IT, saya ingin mencatat tindakan dan solusi agar riwayat penanganan tersimpan.
- Sebagai pihak yang memantau layanan, saya ingin melihat statistik tiket agar dapat mengevaluasi kendala dan layanan IT.

## 5. Prioritas Fitur

### 5.1 Must Have — Wajib untuk MVP

- Login Superadmin.
- Form pembuatan tiket oleh Guest dan Superadmin.
- Nomor tiket unik.
- Dropdown kategori kendala.
- Daftar dan detail tiket.
- Pengaturan prioritas, PIC, dan status.
- Catatan penanganan.
- Pengecekan status tiket menggunakan nomor tiket.
- Dashboard serta pencarian dan filter.
- Pencatatan aktor pembuat dan pengubah tiket.
- Tidak ada fitur upload file Guest.
- Validasi input dan pembatasan informasi yang ditampilkan kepada Guest.

### 5.2 Should Have — Jika Waktu Memungkinkan

- Notifikasi di dalam sistem.
- Laporan sederhana yang dapat dilihat atau dicetak.
- Konfirmasi penyelesaian tiket.

### 5.3 Could Have — Pengembangan Berikutnya

- Login karyawan dan riwayat tiket pribadi.
- Notifikasi email.
- SLA dan pengukuran waktu respons.
- Knowledge base.
- Penilaian kepuasan pengguna.
- Analitik lebih lanjut.

## 6. Functional Requirements

| ID | Kebutuhan Fungsional |
|---|---|
| FR-01 | Sistem menyediakan login untuk Superadmin. |
| FR-02 | Guest dapat membuat tiket tanpa login. |
| FR-03 | Superadmin dapat membuat tiket atas nama karyawan. |
| FR-04 | Form tiket mencatat nama pelapor, departemen/bagian, lokasi atau lantai jika relevan, judul, deskripsi, dan kategori. |
| FR-05 | Kategori dipilih dari dropdown yang dikelola sebagai data referensi. |
| FR-06 | Sistem menghasilkan nomor tiket unik secara otomatis. |
| FR-07 | Superadmin dapat melihat, mencari, memfilter, dan membuka detail tiket. |
| FR-08 | Superadmin dapat menentukan prioritas, PIC, dan status tiket. |
| FR-09 | Superadmin dapat mencatat komentar, tindakan, atau solusi penanganan. |
| FR-10 | Guest dapat mengecek status tiket menggunakan nomor tiket. |
| FR-11 | Sistem mencatat waktu pembuatan dan perubahan tiket. |
| FR-12 | Sistem mencatat nama aktor pembuat dan aktor yang terakhir memperbarui tiket. |
| FR-13 | Dashboard menampilkan ringkasan tiket berdasarkan status, kategori, atau prioritas. |
| FR-14 | Guest tidak dapat mengunggah file bukti kerusakan. |
| FR-15 | Sistem mencatat perubahan penting—minimal perubahan status, assignment PIC, dan penyelesaian—dalam riwayat tiket. |
| FR-16 | Pengecekan status Guest hanya menampilkan informasi yang aman dan tidak menampilkan catatan internal yang sensitif. |

### 6.1 Data pada Form Tiket

Informasi yang direncanakan:
- Nama pelapor.
- Departemen/bagian.
- Lokasi atau lantai jika relevan.
- Judul kendala.
- Deskripsi kendala.
- Kategori kendala.

Prioritas awal ditetapkan oleh Superadmin saat triase agar pengguna tidak perlu menentukan tingkat prioritas teknis sendiri. Keputusan ini perlu dikonfirmasi dengan mentor/Bagian IT sebelum implementasi.

Untuk membantu laporan tanpa lampiran, deskripsi dapat meminta informasi seperti jenis perangkat, lokasi, gejala yang terlihat, dan pesan error jika ada.

### 6.2 Informasi yang Aman untuk Guest

Guest dapat melihat informasi minimum seperti:
- Nomor tiket.
- Judul atau ringkasan laporan.
- Status tiket.
- Tanggal dibuat dan tanggal selesai jika sudah selesai.
- Ringkasan penyelesaian yang memang boleh disampaikan kepada pelapor.

Nama PIC atau komentar penanganan hanya ditampilkan jika disetujui sebagai informasi yang aman oleh Bagian IT. Catatan teknis internal tidak boleh otomatis ditampilkan kepada Guest.

## 7. Rancangan Database dan ERD

### 7.1 Prinsip Rancangan

Untuk MVP, informasi identitas pelapor dan nama aktor pembuat/pengubah disimpan pada tabel utama `tickets`, sesuai arahan rancangan saat ini. Tabel referensi kategori, prioritas, dan status tetap dipisahkan untuk menjaga konsistensi pilihan.

Pendekatan ini menyimpan nama aktor sebagai snapshot teks. Ini menyederhanakan implementasi awal, tetapi bukan audit trail yang lengkap dan kuat. Jika dibutuhkan penelusuran yang lebih baik, rancangan dapat dikembangkan dengan ID aktor dan tabel riwayat perubahan.

### 7.2 Tabel Utama: `tickets`

| Kolom | Fungsi |
|---|---|
| `id` | Primary key tiket. |
| `ticket_number` | Nomor tiket unik yang ditampilkan kepada pelapor. |
| `reporter_name` | Nama karyawan yang mengalami atau melaporkan kendala. |
| `reporter_department` | Departemen/bagian pelapor. |
| `reporter_floor` | Lantai, jika relevan. |
| `location` | Lokasi atau ruangan kendala, jika diperlukan. |
| `title` | Ringkasan kendala. |
| `description` | Penjelasan kendala. |
| `category_id` | Foreign key ke kategori. |
| `priority_id` | Foreign key ke prioritas. |
| `status_id` | Foreign key ke status. |
| `created_by_name` | Nama aktor yang membuat tiket. |
| `created_by_type` | Jenis aktor pembuat, misalnya `Guest` atau `Superadmin`. |
| `updated_by_name` | Nama aktor yang terakhir memperbarui tiket. |
| `pic_name` | Nama PIC penanganan. |
| `resolution_notes` | Ringkasan penyelesaian yang aman untuk ditampilkan sesuai kebijakan. |
| `created_at` | Waktu tiket dibuat. |
| `updated_at` | Waktu perubahan terakhir. |
| `resolved_at` | Waktu tiket berstatus selesai ditangani, jika ada. |
| `closed_at` | Waktu tiket ditutup, jika ada. |

Catatan:
- `ticket_number` harus memiliki constraint `UNIQUE` di database.
- `category_id`, `priority_id`, dan `status_id` merupakan foreign key ke tabel referensi.
- Field wajib dan opsional harus ditentukan saat implementasi berdasarkan kebutuhan yang divalidasi.
- Jika catatan penyelesaian yang aman untuk pelapor berbeda dari catatan internal teknisi, keduanya perlu dipisahkan sebelum fitur komentar internal dibuat.

### 7.3 Tabel Referensi

- `categories`: daftar kategori kendala IT.
- `priorities`: daftar tingkat prioritas.
- `statuses`: daftar status tiket.

Satu kategori, prioritas, atau status dapat digunakan oleh banyak tiket.

### 7.4 Aturan `Created By` dan `Updated By`

| Skenario | `reporter_name` | `created_by_name` | `created_by_type` |
|---|---|---|---|
| Guest membuat tiket sendiri | Nama karyawan | Nama karyawan yang mengisi form | `Guest` |
| Superadmin membuat tiket atas nama karyawan | Nama karyawan yang dilaporkan | Nama Superadmin yang login | `Superadmin` |

Untuk `updated_by_name`, nilai harus mengikuti aktor yang benar-benar melakukan perubahan terakhir. Jika IT memperbarui tiket yang awalnya dibuat Guest, nama yang dicatat adalah petugas IT tersebut, bukan nama pelapor.

Karena Guest tidak login, nama yang diketik di form tidak membuktikan identitas pelapor. Catatan `created_by_name` pada tiket Guest merupakan nama yang dimasukkan dalam form, bukan identitas terautentikasi.

### 7.5 Riwayat Perubahan Tiket

Kolom `updated_by_name` hanya menyimpan aktor terakhir dan tidak dapat menggantikan histori lengkap. Karena PRD mensyaratkan riwayat perubahan penting, MVP perlu memiliki mekanisme untuk menyimpan setiap peristiwa penting, misalnya tabel `ticket_histories` dengan kolom seperti:
- `id`
- `ticket_id`
- `actor_name`
- `actor_type`
- `action`
- `old_value` dan `new_value` jika relevan
- `created_at`

Rancangan tabel riwayat tersebut merupakan rekomendasi implementasi agar FR-15 dapat dipenuhi. Struktur final perlu diselaraskan dengan arahan mentor. Untuk versi sederhana, riwayat dapat mencatat perubahan status, perubahan PIC, perubahan prioritas, dan penyelesaian. Jangan mengklaim histori lengkap jika implementasi hanya menyimpan waktu dan aktor terakhir.

### 7.6 Catatan tentang PIC

Pada rancangan MVP ini, `pic_name` dapat menyimpan nama PIC sebagai teks agar sederhana. Konsekuensinya, sistem belum memvalidasi PIC melalui akun staf. Jika daftar PIC perlu dipilih dari daftar resmi atau beban kerja per teknisi perlu dianalisis, rancangan selanjutnya sebaiknya menggunakan identitas PIC yang terstruktur.

## 8. Aturan Bisnis

1. Setiap tiket memiliki nomor tiket unik.
2. Status awal tiket adalah `Open`.
3. Kategori, prioritas, dan status menggunakan pilihan yang telah ditentukan.
4. Guest tidak wajib login dan tidak dapat mengunggah file.
5. Superadmin dapat membuat tiket atas nama karyawan.
6. Setiap perubahan tiket memperbarui `updated_at` dan `updated_by_name` sesuai aktor yang melakukan perubahan.
7. Perubahan penting—minimal status, PIC, prioritas, dan penyelesaian—dicatat dalam histori.
8. Tiket tidak dapat ditutup tanpa informasi penyelesaian yang memadai.
9. Tiket yang sudah ditutup tetap tersedia sebagai histori dan tidak dihapus sembarangan.
10. Pengecekan tiket oleh Guest hanya menampilkan informasi yang aman untuk pelapor.
11. Tiket yang sedang ditangani harus memiliki PIC sesuai aturan operasional yang disepakati.
12. Alur perubahan status harus mengikuti aturan yang ditetapkan dalam implementasi dan disetujui oleh Bagian IT.

### 8.1 Contoh Kategori Awal

- `HARDWARE` — komputer, laptop, monitor, printer.
- `NETWORK` — LAN, Wi-Fi, koneksi internet.
- `SOFTWARE` — aplikasi atau instalasi perangkat lunak.
- `ACCOUNT & ACCESS` — akun, kata sandi, hak akses.
- `SYSTEM` — sistem atau aplikasi internal.
- `REQUEST` — permintaan instalasi, konfigurasi, atau perangkat.
- `OTHER` — kendala lain.

Kategori final perlu dikonfirmasi dengan Bagian IT.

### 8.2 Contoh Prioritas

| Prioritas | Definisi Awal |
|---|---|
| `Low` | Masalah tidak menghambat pekerjaan utama. |
| `Medium` | Masalah mengganggu sebagian pekerjaan. |
| `High` | Masalah menghambat pekerjaan pengguna atau unit. |
| `Critical` | Masalah berdampak besar terhadap operasional atau banyak pengguna. |

Definisi prioritas dan pihak yang berwenang menetapkannya harus disesuaikan dengan SOP internal.

### 8.3 Contoh Alur Status

`Open` → `Assigned` → `In Progress` → `Waiting` → `Resolved` → `Closed`

- `Open`: tiket dibuat dan menunggu diproses.
- `Assigned`: tiket telah diberikan kepada PIC.
- `In Progress`: penanganan sedang dilakukan.
- `Waiting`: penanganan menunggu informasi, persetujuan, perangkat, vendor, atau kebutuhan lain.
- `Resolved`: penanganan selesai dan solusi telah diberikan.
- `Closed`: tiket dikonfirmasi selesai dan ditutup.

Alur final dapat disesuaikan dengan SOP Bagian IT. Aturan transisi yang diizinkan perlu ditetapkan dalam implementasi.

## 9. Non-Functional Requirements

### NFR-01 — Usability
Form Guest harus sederhana, mudah dipahami karyawan non-teknis, dan hanya meminta informasi yang benar-benar diperlukan.

### NFR-02 — Performance
Halaman utama, daftar tiket, dan proses umum harus memiliki waktu respons yang wajar pada lingkungan jaringan tempat aplikasi dijalankan.

### NFR-03 — Security
Sistem harus menerapkan:
- Autentikasi untuk Superadmin.
- Otorisasi pada seluruh halaman dan aksi pengelolaan tiket.
- Validasi dan sanitasi input sesuai konteks.
- Perlindungan terhadap akses tidak sah.
- Penyimpanan kata sandi secara aman melalui mekanisme framework.
- Perlindungan terhadap penyalahgunaan form publik, misalnya pembatasan request bila dibutuhkan.
- Pembatasan data yang dapat dilihat melalui nomor tiket.
- Tidak menyediakan upload file pada form Guest.

Menonaktifkan upload mengurangi risiko file berbahaya, tetapi tidak menghilangkan seluruh risiko keamanan. Validasi input, perlindungan akses, dan pembatasan informasi tetap diperlukan.

### NFR-04 — Availability
Sistem diharapkan dapat diakses selama jam operasional sesuai infrastruktur dan kebijakan perusahaan. Lingkungan deployment masih perlu dikonfirmasi.

### NFR-05 — Auditability
Aktivitas penting seperti perubahan status, assignment PIC, perubahan prioritas, dan penyelesaian harus dapat ditelusuri melalui riwayat.

### NFR-06 — Maintainability
Struktur aplikasi harus cukup terorganisasi agar fitur dapat dikembangkan setelah MVP tanpa harus membangun ulang seluruh sistem.

## 10. Pencarian, Filter, dan Dashboard

### 10.1 Pencarian dan Filter Superadmin

Pencarian/filter MVP direncanakan berdasarkan:
- Nomor tiket.
- Nama pelapor.
- Kategori.
- Status.
- Prioritas.
- PIC.
- Departemen/bagian.
- Periode tanggal.

### 10.2 Dashboard

Dashboard dasar menampilkan:
- Total tiket.
- Tiket baru atau `Open`.
- Tiket sedang diproses.
- Tiket `Waiting`.
- Tiket selesai (`Resolved` atau `Closed`, sesuai definisi laporan).
- Tiket berprioritas `High` atau `Critical`.
- Ringkasan tiket berdasarkan kategori.

Definisi hitungan status harus konsisten agar tiket tidak dihitung ganda atau salah ditafsirkan.

## 11. Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Karyawan tetap melapor lewat chat atau telepon | IT dapat membuat tiket atas nama karyawan. Sistem menjadi pusat pencatatan, bukan harus langsung menghapus komunikasi langsung. |
| Form terlalu panjang | Wajibkan hanya informasi yang dibutuhkan untuk triase awal. |
| Tidak ada foto bukti kerusakan | Gunakan deskripsi terstruktur: jenis perangkat, lokasi, gejala, dan pesan error. |
| Guest mengirim input yang tidak aman | Validasi input, batasi panjang teks, dan lakukan escaping saat menampilkan kembali data. |
| Status tiket tidak diperbarui | Sediakan dashboard untuk memantau tiket yang masih terbuka dan riwayat perubahan. |
| Nomor tiket digunakan orang lain untuk melihat detail | Batasi informasi yang ditampilkan. Pertimbangkan verifikasi tambahan jika data yang ditampilkan sensitif. |
| Nama aktor tidak akurat | Terapkan aturan `Created By` dan `Updated By` secara konsisten; jelaskan bahwa nama Guest bukan identitas terverifikasi. |
| Histori tidak lengkap | Catat setiap perubahan penting dalam tabel atau mekanisme riwayat, bukan hanya menimpa kolom aktor terakhir. |
| Kategori tidak konsisten | Gunakan master data kategori yang dikelola Superadmin. |

## 12. Success Metrics

Target awal berikut merupakan usulan untuk masa uji coba, bukan hasil yang sudah terbukti:

- Minimal 70% laporan kendala IT yang termasuk dalam cakupan uji coba tercatat sebagai tiket.
- Tiket memiliki informasi pelapor, kategori, status, dan waktu pencatatan yang memadai.
- Petugas IT dapat menemukan dan memantau tiket melalui dashboard.
- Karyawan dapat mengecek status tiket tanpa harus selalu menghubungi IT.
- Data tiket dapat digunakan untuk membuat laporan sederhana berdasarkan kategori, status, prioritas, dan waktu penyelesaian jika datanya tersedia.

Target 70% sebaiknya dievaluasi setelah masa uji coba dan dikonfirmasi bersama Bagian IT. Pengukuran waktu respons atau waktu penyelesaian baru layak dilakukan jika definisi awal dan akhir waktunya telah disepakati.

## 13. Acceptance Criteria MVP

MVP dianggap memenuhi kebutuhan inti apabila:

1. Guest dapat membuat tiket tanpa login.
2. Sistem menghasilkan nomor tiket unik.
3. Tiket baru memiliki status awal `Open`.
4. Superadmin dapat melihat tiket baru dalam daftar tiket.
5. Superadmin dapat membuat tiket atas nama karyawan.
6. Superadmin dapat menentukan prioritas dan PIC.
7. Superadmin dapat memperbarui status tiket.
8. Perubahan penting tercatat dalam riwayat dengan waktu dan aktor.
9. Superadmin dapat menambahkan catatan penanganan.
10. Guest dapat mengecek status menggunakan nomor tiket.
11. Tampilan Guest tidak membocorkan catatan internal atau data sensitif.
12. Guest tidak dapat mengunggah file.
13. Superadmin dapat mencari dan memfilter tiket berdasarkan kriteria yang ditetapkan.
14. Tiket tidak dapat ditutup tanpa informasi penyelesaian yang memadai.
15. Dashboard menampilkan ringkasan status, kategori, atau prioritas.
16. Data tiket dapat digunakan untuk membuat laporan dasar.

## 14. Skenario Utama

### Skenario A — Karyawan Membuat Tiket

1. Karyawan membuka halaman pembuatan tiket tanpa login.
2. Karyawan mengisi nama, bagian, lokasi jika relevan, judul, deskripsi, dan kategori.
3. Karyawan mengirim form.
4. Sistem memvalidasi data dan menyimpan tiket dengan status `Open`.
5. Sistem menghasilkan dan menampilkan nomor tiket unik.
6. Karyawan menyimpan nomor tiket untuk pengecekan status.
7. Superadmin meninjau tiket, menentukan prioritas dan PIC, lalu memperbarui status saat penanganan berjalan.
8. Petugas mencatat tindakan dan ringkasan penyelesaian.
9. Tiket diselesaikan dan ditutup sesuai aturan yang disepakati.

### Skenario B — Laporan melalui Chat, Telepon, atau Komunikasi Langsung

1. Karyawan menyampaikan kendala kepada IT melalui saluran yang tersedia.
2. Petugas IT menerima informasi awal.
3. Superadmin membuat tiket atas nama karyawan, sebelum atau sesudah tindakan langsung sesuai kebutuhan operasional.
4. Sistem menyimpan nama karyawan sebagai pelapor dan nama Superadmin sebagai pembuat tiket.
5. Tiket diproses seperti tiket biasa dan perubahan penting dicatat.
6. Nomor tiket dapat disampaikan kepada karyawan bila sesuai proses kerja.

## 15. Hal yang Perlu Divalidasi dengan Mentor/Bagian IT

Sebelum implementasi final, konfirmasikan:
1. Apakah seluruh permintaan IT perlu dicatat sebagai tiket atau hanya jenis permintaan tertentu?
2. Bagaimana proses pelaporan dan penanganan IT yang berjalan saat ini?
3. Apakah kategori yang diusulkan sesuai dengan klasifikasi yang digunakan tim?
4. Siapa yang berwenang menentukan prioritas dan assignment PIC?
5. Apakah nama PIC cukup disimpan sebagai teks pada MVP?
6. Informasi apa yang aman ditampilkan kepada Guest saat mengecek status?
7. Apakah catatan penanganan perlu dipisah menjadi catatan internal dan ringkasan untuk pelapor?
8. Apakah tiket `Resolved` harus dikonfirmasi karyawan sebelum `Closed`?
9. Apakah tabel histori perubahan masuk cakupan wajib MVP? Rekomendasi rancangan ini: ya, setidaknya untuk perubahan penting.
10. Apakah aplikasi akan ditempatkan pada jaringan internal atau server tertentu?
11. Apakah ada SOP, kebijakan keamanan, atau ketentuan data internal yang harus diikuti?
12. Apakah target adopsi 70% sesuai untuk uji coba awal?

## 16. Keputusan Rancangan yang Perlu Diingat

- PRD ini menggunakan dua role untuk MVP: Guest dan Superadmin.
- Guest tidak login dan tidak mengunggah file.
- Nomor tiket menjadi kunci untuk pengecekan status, sehingga informasi publik yang ditampilkan harus dibatasi.
- `created_by_name` dan `updated_by_name` menyimpan snapshot nama aktor, bukan pengganti audit trail.
- Tabel histori direkomendasikan untuk memenuhi kebutuhan riwayat perubahan.
- Tabel referensi kategori, prioritas, dan status tetap dipisahkan.
- Nama PIC masih dapat berupa teks pada MVP, dengan konsekuensi validasi dan analisis beban kerja per teknisi terbatas.
- Semua asumsi yang berkaitan dengan SOP dan praktik kerja BKI perlu divalidasi; dokumen ini tidak mengklaim bahwa asumsi tersebut sudah menjadi prosedur resmi perusahaan.

---

**Status Dokumen:** Draft  
**Tahap:** Validasi kebutuhan dan rancangan MVP  
**Langkah Berikutnya:** Tinjau bersama mentor/Bagian IT, sepakati aturan bisnis yang masih terbuka, lalu turunkan kebutuhan menjadi ERD final, alur sistem, dan backlog implementasi.
