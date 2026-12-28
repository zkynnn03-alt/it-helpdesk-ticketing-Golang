# Design Brief — Web Ticketing IT Helpdesk Internal

**Versi:** 1.0  
**Status:** Draft untuk validasi mentor/Bagian IT  
**Tahap:** Design specification sebelum implementasi

## Ringkasan keputusan desain

Produk ini bukan sekadar formulir pengaduan dan bukan pula dashboard analitik yang kompleks. Produk ini adalah **alat pencatatan dan pemantauan layanan IT internal** dengan dua pengalaman yang sengaja dibedakan: pengalaman karyawan yang cepat dan tanpa login, serta pengalaman Superadmin yang terstruktur untuk mengelola pekerjaan.

Arah desain yang ditetapkan:

- **Guest: sederhana dan meyakinkan.** Satu halaman utama dengan dua tindakan utama: buat tiket dan cek status. Tidak perlu akun atau memahami istilah teknis helpdesk.
- **Superadmin: padat informasi, bukan padat dekorasi.** Dashboard, tabel tiket, filter, detail tiket, penugasan, dan catatan penanganan menjadi pusat pekerjaan harian.
- **Informasi status harus aman dan dapat dipahami.** Nomor tiket menjadi kunci pencarian, tetapi halaman Guest tidak boleh menampilkan catatan internal, informasi sensitif, atau data tiket orang lain yang tidak semestinya terlihat.

**Asumsi desain penting:** aplikasi berbasis web, bahasa utama Indonesia, digunakan di lingkungan kantor, dan tampilan desktop menjadi prioritas untuk Superadmin. Ini adalah keputusan desain awal, bukan klaim tentang standar visual resmi perusahaan. Logo, brand guideline, dan kebutuhan keamanan aktual harus dikonfirmasi kepada mentor sebelum finalisasi.

## 1. Design principles — 3 aturan wajib

### 1.1 Selesaikan tugas, bukan menambah langkah

Setiap layar harus memiliki satu tindakan utama yang jelas. Guest langsung melihat pilihan buat tiket atau cek status; Superadmin langsung melihat tiket yang perlu ditangani. Jangan mewajibkan login karyawan, membuat profil, atau melewati halaman promosi.

**Tes keputusan:** pengguna baru harus dapat menemukan tindakan utamanya dalam 5 detik tanpa instruksi tambahan.

### 1.2 Status dan tanggung jawab selalu terlihat

Tiket bukan sekadar baris data. Status, prioritas, PIC, waktu pembaruan, dan tindakan berikutnya harus mudah ditemukan. Perubahan penting harus menghasilkan umpan balik yang eksplisit.

**Tes keputusan:** Superadmin dapat menjawab “apa masalahnya, siapa yang menangani, dan sedang di tahap apa?” tanpa membuka banyak halaman.

### 1.3 Kejelasan lebih penting daripada dekorasi

Warna, ikon, grafik, dan badge harus menyampaikan informasi atau membantu tindakan. Status tidak boleh dibedakan hanya dengan warna. Jangan memakai animasi berlebihan, kartu dekoratif yang tidak memberi informasi, atau istilah teknis tanpa penjelasan.

**Tes keputusan:** setiap elemen visual harus membantu pengguna mengenali informasi, mengambil tindakan, atau memahami hasil.

### 1.4 Motion dan feedback interaksi

Gunakan animasi singkat untuk membantu orientasi dan memberi umpan balik, bukan sebagai dekorasi:

- Transisi halaman cukup berupa fade dan pergeseran kecil dengan durasi sekitar 200 ms.
- Tombol, tautan, dan kontrol form memberi transisi warna, border, atau bayangan yang halus saat hover, focus, dan pressed.
- Kartu aksi yang dapat diklik boleh terangkat sedikit saat hover; kartu informasi yang tidak interaktif tetap statis.
- Hindari animasi berulang, parallax, stagger panjang, atau animasi yang menunda akses ke konten.
- Hormati preferensi perangkat `prefers-reduced-motion`; animasi harus dapat dikurangi tanpa menghilangkan informasi atau fungsi.
- Perubahan status dan hasil aksi tetap disampaikan melalui label, riwayat, atau notifikasi yang eksplisit—bukan animasi saja.

## 2. Visual direction

### Arah visual: “Institutional clarity”

Karakter visual yang dipilih adalah **profesional, tenang, presisi, dan operasional**. Sistem harus terasa seperti aplikasi kerja internal perusahaan, bukan aplikasi konsumen, bukan halaman pemasaran, dan bukan replika dashboard admin generik yang penuh warna.

### Palet visual utama

- **Navy `#174A8B`:** warna utama navigasi dan tombol primer; memberi kesan tepercaya dan terstruktur.
- **Netral terang `#F4F6F9`:** latar aplikasi yang mengurangi kelelahan saat membaca tabel dan formulir.
- **Hijau `#176B50`:** keberhasilan dan status selesai.
- **Amber `#8B5700`:** perhatian dan kondisi yang perlu ditindaklanjuti.
- **Merah `#B42318`:** error, validasi gagal, dan aksi berisiko.

### Referensi visual yang dituju

Gunakan pola antarmuka dari tiga jenis produk sebagai referensi pola, bukan untuk menyalin tampilannya:

- **ITSM/helpdesk:** tabel tiket yang mudah dipindai, status eksplisit, detail dan riwayat penanganan jelas.
- **Enterprise resource tools:** navigasi konsisten, form terstruktur, kontrol berlabel jelas, dan konfirmasi yang dapat diprediksi.
- **Accessible data tables:** header kolom terbaca, filter terpisah dari data, pagination, dan indikator status yang tidak hanya mengandalkan warna.

### Yang harus dihindari

- Gradien neon, efek kaca (*glassmorphism*), dan bayangan tebal.
- Dashboard dengan banyak grafik yang tidak menjawab pertanyaan operasional.
- Sidebar terlalu lebar, terlalu banyak level navigasi, atau menu ikon tanpa label.
- Form satu kolom yang terlalu panjang tanpa pengelompokan.
- Tabel yang memaksa pengguna membaca seluruh deskripsi masalah pada setiap baris.
- Badge dengan warna berbeda untuk setiap kategori tanpa aturan.
- Status internal dan status yang aman untuk Guest ditampilkan sebagai informasi yang sama.
- Teks abu-abu pucat, placeholder sebagai satu-satunya label, serta tombol yang hanya dapat dikenali melalui ikon.

### Tipografi

Gunakan **Inter** sebagai font utama karena bentuk hurufnya jelas pada ukuran UI kecil, angka dan label tabel relatif mudah dipindai, serta tersedia luas dalam ekosistem web. Jika penggunaan font eksternal dibatasi, gunakan `Arial, sans-serif` sebagai fallback. Hindari font display/dekoratif untuk dashboard operasional.

## 3. Design tokens

Token berikut menjadi dasar desain di Figma dan nantinya dapat diterjemahkan menjadi CSS variables. Warna ini adalah usulan produk, bukan palet resmi BKI.

### 3.1 Palet warna

| Token | Hex | Penggunaan |
|---|---|---|
| Primary / Navy | `#174A8B` | Tombol utama, navigasi aktif, tautan penting |
| Primary Hover | `#123B70` | Hover dan pressed pada tombol primer |
| Primary Tint | `#E8F1FC` | Latar pilihan aktif dan highlight ringan |
| App Background | `#F4F6F9` | Latar area aplikasi |
| Surface | `#FFFFFF` | Kartu, form, tabel, modal |
| Text Primary | `#172B4D` | Judul dan teks utama |
| Text Secondary | `#526174` | Deskripsi, metadata, label pendukung |
| Border | `#D9E0E8` | Border input, pemisah tabel, batas kartu |
| Success | `#176B50` | Pesan berhasil dan status selesai |
| Success Tint | `#E4F4EE` | Latar status berhasil |
| Warning | `#8B5700` | Status menunggu atau perlu perhatian |
| Warning Tint | `#FDF0D8` | Latar status peringatan |
| Danger | `#B42318` | Validasi gagal, aksi berisiko, error |
| Danger Tint | `#FEECEB` | Latar pesan kesalahan |
| Info | `#175CD3` | Informasi dan status informatif |

**Aturan warna status:** warna membantu pengenalan, tetapi label teks tetap wajib.

| Status | Warna indikator | Label |
|---|---|---|
| Open | Biru | Terbuka |
| Assigned | Ungu | Ditugaskan |
| In Progress | Biru tua | Sedang dikerjakan |
| Waiting | Amber | Menunggu |
| Resolved | Hijau | Selesai ditangani |
| Closed | Abu-abu | Ditutup |

Warna status merupakan rekomendasi visual. Makna dan urutan status harus dikonfirmasi dengan alur kerja aktual IT.

**Prioritas tiket:**

- Low — abu-abu netral.
- Medium — biru.
- High — amber.
- Critical — merah.

Prioritas tidak boleh hanya diwakili oleh titik warna. Tampilkan teks seperti **Critical**, terutama pada tabel, detail tiket, dan dashboard.

### 3.2 Skala tipografi

| Token | Ukuran / line-height | Penggunaan |
|---|---|---|
| Display | 32 / 40 px | Angka atau headline halaman Guest |
| H1 | 28 / 36 px | Judul halaman utama |
| H2 | 22 / 30 px | Judul section utama |
| H3 | 18 / 26 px | Judul panel atau card |
| Body | 16 / 24 px | Isi utama dan formulir Guest |
| Body Small | 14 / 20 px | Tabel, metadata, deskripsi pendukung |
| Label | 14 / 20 px | Label input dan filter |
| Caption | 12 / 16 px | Timestamp dan keterangan sekunder |
| Button | 14 / 20 px, weight 600 | Label tombol |

Gunakan bobot 400 untuk isi, 500 untuk label penting, dan 600 untuk tombol serta judul. Hindari ukuran teks utama di bawah 14 px. Caption 12 px hanya untuk informasi sekunder yang tidak kritis.

### 3.3 Skala spacing

Gunakan kelipatan dasar 4 px agar ritme layout terjaga.

| Token | Nilai | Penggunaan |
|---|---:|---|
| `space-1` | 4 px | Jarak ikon dengan teks |
| `space-2` | 8 px | Jarak elemen yang berhubungan |
| `space-3` | 12 px | Jarak label dengan input |
| `space-4` | 16 px | Padding kontrol dan jarak form |
| `space-5` | 20 px | Jarak antarkomponen |
| `space-6` | 24 px | Padding card dan jarak section kecil |
| `space-8` | 32 px | Jarak section |
| `space-10` | 40 px | Pemisahan blok utama |
| `space-12` | 48 px | Jarak antarkelompok besar |
| `space-16` | 64 px | Ruang kosong halaman Guest |

Padding halaman: 24–32 px di desktop, 20–24 px di tablet, dan 16 px di mobile.

### 3.4 Radius, border, dan shadow

| Token | Nilai | Aturan |
|---|---|---|
| Radius small | 4 px | Badge kecil dan kontrol ringkas |
| Radius medium | 8 px | Input, tombol, dropdown |
| Radius large | 12 px | Card dan panel |
| Radius extra-large | 16 px | Modal atau panel utama yang luas |
| Border | `1px solid #D9E0E8` | Batas komponen standar |
| Shadow subtle | `0 1px 2px rgba(16,24,40,.06)` | Card bila diperlukan |
| Shadow overlay | `0 8px 24px rgba(16,24,40,.12)` | Modal dan popover |

Tabel dan formulir lebih banyak menggunakan border daripada shadow. Shadow hanya menandai lapisan yang mengambang di atas halaman.

### 3.5 Ukuran kontrol

- Input dan dropdown: tinggi minimum 44 px.
- Tombol standar: 44 px.
- Ikon: 16 px untuk kontrol kecil, 20 px untuk aksi utama.
- Target sentuh mobile: idealnya 44 × 44 px atau lebih.
- Lebar konten Guest: maksimum sekitar 720 px.
- Lebar konten Superadmin: area kerja penuh dengan batas keterbacaan pada panel detail.

## 4. Screen inventory

| ID | Screen | Pengguna | Prioritas | Tujuan |
|---|---|---|---|---|
| G-01 | Beranda Helpdesk | Guest | MVP | Memilih buat tiket atau cek status |
| G-02 | Form Buat Tiket | Guest | MVP | Mencatat kendala/permintaan IT |
| G-03 | Tiket Berhasil Dibuat | Guest | MVP | Menunjukkan nomor tiket dan langkah berikutnya |
| G-04 | Cek Status Tiket | Guest | MVP | Memasukkan nomor tiket |
| G-05 | Detail Status Guest | Guest | MVP | Melihat status dan informasi yang aman |
| A-01 | Login Superadmin | Superadmin | MVP | Autentikasi petugas IT |
| A-02 | Dashboard Superadmin | Superadmin | MVP | Melihat kondisi dan beban tiket |
| A-03 | Daftar Tiket | Superadmin | MVP | Mencari, menyaring, dan membuka tiket |
| A-04 | Detail Tiket | Superadmin | MVP | Memahami masalah dan riwayat penanganan |
| A-05 | Buat Tiket atas Nama Karyawan | Superadmin | MVP | Mencatat laporan dari chat, telepon, atau langsung |
| A-06 | Form Edit/Penanganan Tiket | Superadmin | MVP | Mengubah prioritas, PIC, status, dan catatan |
| A-07 | Master Kategori/Prioritas/Status | Superadmin | MVP bersyarat | Mengelola referensi jika diperlukan |
| A-08 | Laporan Dasar | Superadmin | Should have | Membaca ringkasan tiket dan pola kategori |
| A-09 | Riwayat Perubahan | Superadmin | MVP bila audit trail disetujui | Menelusuri siapa mengubah apa dan kapan |
| X-01 | Halaman Tidak Ditemukan | Semua | MVP | Menangani URL/halaman yang tidak tersedia |
| X-02 | Akses Ditolak/Sesi Berakhir | Superadmin | MVP | Memberikan jalur pemulihan |

Catatan:
- A-05 tidak boleh disamakan secara visual dengan form Guest. UI harus menunjukkan bahwa tiket dibuat oleh Superadmin atas nama karyawan.
- A-07 dipertahankan hanya jika master data memang dikelola melalui aplikasi.
- A-09 memerlukan penyimpanan riwayat perubahan yang memadai. `updated_by_name` saja hanya menunjukkan pengubah terakhir, bukan keseluruhan riwayat.

## 5. User flow per journey utama

### 5.1 Guest membuat tiket

1. Guest masuk ke beranda.
2. Memilih **Buat Tiket**.
3. Mengisi nama, departemen, lokasi/lantai, judul, deskripsi, dan kategori.
4. Sistem menjelaskan bahwa upload file tidak tersedia dan deskripsi harus cukup jelas.
5. Guest mengirim form.
6. Jika validasi gagal, fokus berpindah ke error pertama dan nilai form tidak hilang.
7. Jika penyimpanan berhasil, sistem menampilkan nomor tiket unik, waktu pencatatan, tombol **Salin Nomor Tiket**, dan **Cek Status**.
8. Guest diberi instruksi menyimpan nomor tiket untuk pemeriksaan berikutnya.

```mermaid
flowchart TD
    A[Beranda Helpdesk] --> B[Pilih Buat Tiket]
    B --> C[Isi identitas dan lokasi]
    C --> D[Isi judul, deskripsi, kategori]
    D --> E{Validasi form}
    E -->|Gagal| F[Tampilkan error pada field]
    F --> C
    E -->|Valid| G[Kirim tiket]
    G --> H{Penyimpanan berhasil?}
    H -->|Tidak| I[Pesan gagal dan pertahankan input]
    I --> G
    H -->|Ya| J[Tampilkan nomor tiket]
    J --> K[Salin nomor tiket]
    J --> L[Cek status tiket]
```

**Prinsip:** nomor tiket baru boleh ditampilkan sebagai berhasil setelah server mengonfirmasi penyimpanan.

### 5.2 Guest mengecek status

1. Guest memasukkan nomor tiket.
2. Sistem menerima variasi huruf besar/kecil bila format nomor tidak membedakannya.
3. Guest menekan **Cari Status**.
4. Jika tiket tidak ditemukan, pesan meminta pengguna memeriksa nomor.
5. Jika ditemukan, sistem menampilkan nomor, judul/ringkasan, kategori, status, waktu pembaruan, dan informasi penyelesaian yang aman.
6. Guest tidak melihat catatan internal, informasi sensitif, atau data yang tidak perlu.

```mermaid
flowchart TD
    A[Beranda atau Cek Status] --> B[Masukkan nomor tiket]
    B --> C[Cari]
    C --> D{Tiket ditemukan?}
    D -->|Tidak| E[Pesan tidak ditemukan]
    E --> B
    D -->|Ya| F[Validasi informasi yang boleh dilihat]
    F --> G[Tampilkan status dan ringkasan aman]
    G --> H{Ada informasi penyelesaian?}
    H -->|Ya| I[Tampilkan ringkasan solusi yang aman]
    H -->|Belum| J[Tampilkan status terakhir dan waktu pembaruan]
```

**Keputusan keamanan:** nomor tiket bukan bukti identitas yang kuat. Jika data tiket berpotensi sensitif, perlu validasi tambahan—misalnya kode verifikasi—berdasarkan kebijakan IT. Jangan menampilkan nama lengkap PIC atau catatan internal otomatis hanya karena seseorang mengetahui nomor tiket.

### 5.3 Superadmin login

1. Superadmin membuka halaman login.
2. Mengisi username dan password.
3. Tombol masuk menampilkan state loading dan mencegah pengiriman berulang.
4. Jika gagal, tampilkan pesan umum seperti “Username atau password tidak sesuai” tanpa mengungkap akun mana yang valid.
5. Jika berhasil, arahkan ke dashboard.
6. Sesi kedaluwarsa mengarahkan pengguna kembali ke login dengan penjelasan.

```mermaid
flowchart TD
    A[Halaman Login] --> B[Masukkan username dan password]
    B --> C[Masuk]
    C --> D{Kredensial valid?}
    D -->|Tidak| E[Pesan gagal yang aman]
    E --> B
    D -->|Ya| F[Dashboard]
    F --> G[Daftar Tiket]
```

### 5.4 Superadmin menangani tiket

1. Melihat ringkasan tiket di dashboard.
2. Membuka daftar tiket, mencari atau menerapkan filter.
3. Membuka detail tiket.
4. Memeriksa deskripsi, kategori, prioritas, status, PIC, dan catatan sebelumnya.
5. Mengubah prioritas atau PIC bila diperlukan.
6. Memperbarui status sesuai proses aktual.
7. Menambahkan catatan penanganan.
8. Menekan **Simpan Perubahan**.
9. Sistem mengonfirmasi penyimpanan, memperbarui timestamp, nama pengubah terakhir, dan riwayat bila tersedia.
10. Jika status diubah ke Resolved atau Closed, sistem menerapkan aturan penyelesaian yang disepakati.

```mermaid
flowchart TD
    A[Dashboard] --> B[Buka daftar tiket]
    B --> C[Filter atau cari tiket]
    C --> D[Buka detail tiket]
    D --> E[Evaluasi laporan]
    E --> F[Tetapkan prioritas dan PIC]
    F --> G[Perbarui status]
    G --> H[Tambahkan catatan penanganan]
    H --> I[Simpan perubahan]
    I --> J{Berhasil?}
    J -->|Tidak| K[Error dan pertahankan perubahan]
    K --> I
    J -->|Ya| L[Perbarui detail dan riwayat]
```

### 5.5 Superadmin mencatat laporan offline

1. Memilih **Buat Tiket atas Nama Karyawan**.
2. Mengisi identitas pelapor dan lokasi.
3. Mengisi ringkasan kendala berdasarkan laporan yang diterima.
4. Memilih kategori dan prioritas awal.
5. Sistem membedakan pelapor dari pembuat tiket.
6. Superadmin menyimpan tiket.
7. Sistem membuat nomor tiket unik dan mencatat Superadmin sebagai pembuat.
8. Superadmin menyampaikan nomor tiket kepada karyawan jika sesuai proses kerja.

## 6. Layout per screen

### G-01 — Beranda Helpdesk

Susunan:
1. Header ringkas: identitas layanan dan tautan Cek Status.
2. Headline dan penjelasan satu kalimat.
3. Dua pilihan tindakan yang mudah dibedakan.
4. Keterangan bantuan singkat tentang cara menyusun deskripsi.
5. Footer kecil berisi informasi layanan atau kontak resmi jika disediakan.

**Primary action:** Buat Tiket.  
**Secondary action:** Cek Status.

Jangan menampilkan dashboard, grafik, daftar tiket orang lain, atau login karyawan di beranda Guest.

### G-02 — Form Buat Tiket

Susun form menjadi tiga kelompok:
1. **Informasi pelapor:** nama, departemen, lokasi/lantai.
2. **Detail kendala:** judul, kategori, deskripsi.
3. **Konfirmasi:** pemberitahuan tanpa upload, persetujuan informasi benar bila diwajibkan, tombol kirim.

| Field | Kontrol | Aturan desain |
|---|---|---|
| Nama pelapor | Text input | Label permanen; wajib |
| Departemen | Text input atau dropdown | Dropdown hanya jika daftar resmi tersedia |
| Lokasi/lantai | Text input atau dropdown | Jangan mengasumsikan daftar lokasi sebelum divalidasi |
| Judul kendala | Text input | Ringkas, jelas, wajib |
| Kategori | Dropdown | Pilihan baku dari PRD |
| Deskripsi | Textarea | Petunjuk: apa yang terjadi, sejak kapan, dampaknya |
| Lampiran | Tidak tersedia | Tampilkan penjelasan; jangan render upload disabled |

Tombol **Kirim Tiket** ditempatkan setelah seluruh field. Tombol sekunder **Batal/Kembali** tidak boleh terlihat setara dengan tindakan utama.

Form tidak menggunakan placeholder sebagai pengganti label. Validasi terjadi saat blur atau saat submit, bukan menampilkan error merah pada semua field sejak halaman dibuka.

### G-03 — Tiket Berhasil Dibuat

1. Ikon keberhasilan dan heading “Tiket berhasil dicatat”.
2. Nomor tiket dalam ukuran besar dan mudah disalin.
3. Tombol **Salin Nomor Tiket**.
4. Waktu tiket dibuat.
5. Instruksi untuk menyimpan nomor tiket.
6. Tombol utama **Cek Status Tiket** dan tautan **Buat Tiket Lain**.

Nomor tiket adalah fokus utama layar ini. Jangan menyembunyikannya dalam teks kecil atau hanya menampilkannya sesaat lewat toast.

### G-04 — Cek Status Tiket

- Judul: “Cek status tiket”.
- Instruksi satu kalimat.
- Satu input nomor tiket.
- Tombol **Cari Status**.
- Contoh format nomor tiket, jika format final sudah ditetapkan.
- Pesan bantuan untuk nomor yang salah atau tiket yang tidak ditemukan.

Primary action: Cari Status. Tidak perlu memaksa pengguna mengisi ulang nomor tiket pada halaman berikutnya jika pencarian gagal.

### G-05 — Detail Status Guest

Urutan informasi:
1. Nomor tiket dan status terkini.
2. Judul dan ringkasan laporan yang aman.
3. Kategori dan tanggal dibuat.
4. Waktu pembaruan terakhir.
5. Ringkasan penyelesaian jika tersedia dan aman dibagikan.
6. Langkah berikutnya, bila ada.

Jangan menampilkan tombol untuk mengubah status, menugaskan PIC, melihat data internal, atau mengedit laporan. Informasi PIC hanya ditampilkan jika kebijakan privasi menyetujuinya.

### A-01 — Login Superadmin

- Panel login di tengah area konten.
- Identitas aplikasi, heading “Login Superadmin”, username, password, dan tombol Masuk.
- Tombol tampil/sembunyikan password harus memiliki label aksesibel.
- Pesan error diletakkan dekat form.
- Hindari informasi sensitif di halaman login.

Primary action: Masuk.

### A-02 — Dashboard Superadmin

Susunan desktop:
- Sidebar: Dashboard, Tiket, Laporan, Master Data (jika diaktifkan).
- Header: judul halaman, pencarian atau aksi cepat, identitas pengguna, logout.
- Baris pertama: kartu metrik.
- Bagian utama: daftar tiket prioritas/perlu perhatian.
- Bagian bawah: ringkasan status dan kategori jika berguna untuk keputusan operasional.

Metrik yang disarankan: tiket terbuka, sedang dikerjakan, menunggu, dan selesai dalam periode tertentu. Setiap angka harus menjelaskan rentang waktu atau definisi hitungannya. Jangan menampilkan grafik yang tidak memiliki tindakan lanjutan.

### A-03 — Daftar Tiket

1. Judul “Tiket” dan tombol **Buat Tiket**.
2. Search input yang mencari nomor tiket dan judul.
3. Filter status, prioritas, kategori, PIC, serta rentang tanggal jika dibutuhkan.
4. Tabel tiket.
5. Pagination, jumlah hasil, dan state tanpa hasil.

Kolom utama desktop:
- Nomor tiket
- Judul
- Kategori
- Prioritas
- Status
- PIC
- Terakhir diperbarui
- Aksi buka detail

Nama pelapor bisa ditambahkan jika diperlukan operasional, tetapi hindari menjejalkan terlalu banyak kolom. Deskripsi panjang cukup muncul pada detail.

### A-04 — Detail Tiket

Bagi halaman menjadi dua kolom pada desktop:
- **Kolom utama:** nomor tiket, judul, deskripsi, informasi pelapor, catatan penanganan, riwayat perubahan.
- **Panel samping:** status, prioritas, PIC, kategori, waktu dibuat, waktu pembaruan, tindakan edit.

Urutan prioritas informasi:
1. Nomor tiket dan status.
2. Judul dan deskripsi masalah.
3. Prioritas serta PIC.
4. Form penanganan dan catatan terbaru.
5. Riwayat perubahan.
6. Metadata pelapor dan waktu.

Pada layar sempit, panel samping berpindah ke bagian atas atau menjadi panel ringkas yang dapat dibuka. Jangan menyembunyikan status dan prioritas di bawah riwayat panjang.

### A-05 — Buat Tiket atas Nama Karyawan

Gunakan form mirip G-02, tetapi tambahkan bagian **Pencatatan oleh IT**.

Tampilkan penjelasan tetap: “Tiket ini dicatat oleh Superadmin berdasarkan laporan yang diterima dari karyawan.”

- Informasi pelapor terpisah secara visual dari identitas pembuat.
- Field PIC dan prioritas awal tersedia jika diperlukan.
- Identitas pembuat berasal dari sesi Superadmin, bukan teks bebas.
- Setelah simpan, nomor tiket muncul di halaman konfirmasi admin.

### A-06 — Form Penanganan Tiket

Gunakan panel atau halaman detail, bukan modal kecil untuk semua tindakan. Penanganan dapat melibatkan beberapa field dan catatan yang perlu dibaca.

Field:
- Prioritas
- PIC
- Status
- Catatan penanganan
- Catatan penyelesaian, bila status masuk tahap selesai

Tombol utama **Simpan Perubahan**. Untuk aksi berisiko seperti penutupan tiket, minta konfirmasi dan pastikan aturan bisnis jelas. Jika penyelesaian diwajibkan sebelum Closed, tampilkan validasi pada field catatan penyelesaian.

### A-07 sampai A-09 — Master Data, Laporan, Riwayat

- **Master Data:** tabel ringkas kategori/prioritas/status, aksi tambah/edit hanya jika diizinkan. Jangan sediakan hapus jika data sudah digunakan tiket tanpa aturan dampak yang jelas.
- **Laporan:** filter periode, ringkasan jumlah tiket, distribusi status/kategori/prioritas, dan tabel data. Ekspor hanya ditambahkan bila masuk scope dan kebijakan data mengizinkan.
- **Riwayat:** urutan kronologis, nama aktor, waktu, jenis perubahan, serta nilai sebelum/sesudah bila tersedia. Catatan internal dan perubahan sensitif tidak boleh muncul di halaman Guest.

## 7. Component library dan state reusable

| Komponen | Variant | State wajib |
|---|---|---|
| Button | Primary, secondary, tertiary, danger, icon-only | Default, hover, focus, pressed, loading, disabled |
| Text input | Text, password, search, ticket number | Empty, filled, focus, error, disabled, read-only |
| Textarea | Deskripsi, catatan penanganan | Empty, filled, focus, error, disabled |
| Select | Kategori, status, prioritas, PIC | Closed, open, selected, searching, empty, error, disabled |
| Status badge | Open, Assigned, In Progress, Waiting, Resolved, Closed | Normal, high contrast; selalu dengan label |
| Priority indicator | Low, Medium, High, Critical | Normal dan urgent |
| Card | Metric, summary, action | Default, hover jika dapat diklik, loading, empty |
| Data table | Ticket list, master data, report | Loading, populated, empty, no results, error |
| Pagination | Compact, standard | Normal, first page, last page, disabled |
| Filter chip | Status, kategori, prioritas, PIC | Active, removable, disabled |
| Alert | Info, success, warning, error | Persistent, dismissible jika aman |
| Toast | Success, error, info | Enter, visible, dismissed |
| Modal/dialog | Confirm, destructive action | Open, closing, busy, error |
| Timeline item | Created, assigned, status changed, note added | Normal, latest, restricted |
| Skeleton | Table row, card, detail | Loading |
| Empty state | No tickets, no results, no history | Default dan action-bearing |
| Navigation item | Default, active | Hover, focus, active, disabled |
| Copy ticket number | Inline, prominent | Ready, copied, failure |
| Form field wrapper | Standard, required, optional | Help text, validation error, disabled |

### Aturan component library

**Button**
- Satu primary action per konteks utama.
- Label berupa kata kerja: “Kirim Tiket”, “Simpan Perubahan”, “Cari Status”.
- Saat loading, tombol tidak menerima submit berulang dan label menjelaskan tindakan, misalnya “Menyimpan…”.
- Tombol disabled harus memiliki alasan yang dapat dipahami jika penyebabnya tidak jelas.

**Form field**
- Label selalu terlihat.
- Indikator wajib tidak bergantung pada warna.
- Error menjelaskan apa yang salah dan bagaimana memperbaikinya.
- Help text dan error terhubung secara aksesibel.
- Nilai yang telah diisi tidak dihapus saat server mengembalikan error.

**Status badge**
- Label teks wajib.
- Bentuk dan warna konsisten pada tabel, dashboard, dan detail.
- Detail tetap menjelaskan status dan waktu pembaruan.

**Data table**
- Header kolom jelas dan dapat dibedakan.
- Baris dapat dibuka melalui tautan atau tombol eksplisit.
- Filter aktif dapat dihapus satu per satu dan tersedia aksi “Reset filter”.
- Sorting menunjukkan kolom dan arah pengurutan.
- Pada mobile, tabel berubah menjadi kartu atau daftar ringkas, bukan sekadar mengecilkan semua kolom.

**Timeline**
- Setiap item memiliki aktor, waktu, dan deskripsi tindakan.
- Perubahan status dibedakan dari komentar.
- Catatan internal dan catatan aman untuk Guest dibedakan di level data dan UI.

## 8. Empty, loading, error, success, dan offline states

Prinsip global: **tidak ada layar kunci yang boleh tampak kosong tanpa penjelasan**. Setiap state harus menjelaskan kondisi saat ini dan tindakan berikutnya.

| Screen kunci | Empty | Loading | Error | Success | Offline/gangguan koneksi |
|---|---|---|---|---|---|
| G-01 Beranda | Beranda tetap berfungsi | Umumnya tidak perlu | Pesan bila konfigurasi gagal | Navigasi berhasil | Form dapat terbuka, operasi server memerlukan koneksi |
| G-02 Buat Tiket | Form kosong dengan label/petunjuk | Tombol “Mengirim…” dan cegah submit ganda | Error field/server; pertahankan input | Arahkan ke konfirmasi dengan nomor tiket | Pertahankan form; tiket belum dikonfirmasi tersimpan |
| G-03 Konfirmasi | Jangan tampilkan sebelum tiket valid | Tampilkan bila konfirmasi server diproses | Jangan mengklaim berhasil; sediakan jalur kembali | Nomor tiket, tombol salin, instruksi | Jika respons server hilang, jangan langsung kirim ulang tanpa pemeriksaan |
| G-04 Cek Status | Instruksi masukkan nomor tiket | Tombol loading dan indikator pencarian | Bedakan nomor tidak ditemukan, format salah, dan server gagal | Hasil aman tampil | Jangan menyatakan tiket tidak ditemukan akibat koneksi gagal |
| G-05 Detail Guest | Tidak ada detail sebelum pencarian valid | Skeleton detail | Pisahkan tiket tidak tersedia dan koneksi bermasalah | Detail status aman | Cache hanya bila kebijakan keamanan mengizinkan; beri label waktu data |
| A-01 Login | Form kosong | Tombol loading, cegah submit ganda | Pesan autentikasi generik atau gangguan server | Arahkan ke dashboard | Jangan menganggap login berhasil; sediakan coba lagi |
| A-02 Dashboard | Empty state bila belum ada tiket | Skeleton kartu dan tabel | Banner error dengan aksi muat ulang | Metrik dan tiket terbaru tampil | Tampilkan waktu data terakhir bila aman; jangan samarkan data lama sebagai live |
| A-03 Daftar Tiket | “Belum ada tiket” dan tombol buat tiket | Skeleton baris | Pesan gagal memuat dan tombol coba lagi | Daftar dan jumlah hasil tampil | Pertahankan filter; beri tanda data belum diperbarui |
| A-04 Detail Tiket | Tidak ditemukan bila ID tidak ada | Skeleton detail | Pisahkan tidak ditemukan, akses ditolak, dan server gagal | Detail terbaru dan timestamp tampil | Jangan mengizinkan perubahan status lokal tanpa konfirmasi server |
| A-06 Penanganan | Form hanya jika tiket valid | Tombol menyimpan dan cegah perubahan ganda | Error field/server; pertahankan perubahan lokal | Notifikasi berhasil, detail dan riwayat diperbarui | Tahan perubahan sementara, beri peringatan belum tersimpan; jangan menjanjikan sinkronisasi otomatis |

### Pesan state yang disarankan

- **Empty list:** “Belum ada tiket yang sesuai.” Tombol: **Buat Tiket** atau **Reset Filter** sesuai konteks.
- **Ticket not found:** “Nomor tiket tidak ditemukan. Periksa kembali nomor yang Anda masukkan.”
- **Server error:** “Data belum dapat dimuat. Coba lagi beberapa saat.”
- **Save success:** “Perubahan berhasil disimpan.”
- **Connection error:** “Koneksi bermasalah. Perubahan Anda belum dikonfirmasi tersimpan.”
- **No permission:** “Anda tidak memiliki akses ke halaman ini.”

Jangan menggunakan “Tidak ada tiket” untuk kondisi gagal memuat data. Jangan menggunakan indikator merah untuk error yang sebenarnya hanya berarti tidak ada hasil pencarian.

## 9. Responsive behaviour

Desain dimulai dari mobile untuk alur Guest, lalu desktop untuk pengelolaan Superadmin. Tidak berarti seluruh dashboard harus dibuat mobile-first secara identik; tiap role memiliki pola penggunaan berbeda.

### Breakpoint yang ditetapkan

| Range viewport | Perilaku |
|---|---|
| Mobile: < 640 px | Satu kolom, tombol lebar penuh untuk aksi utama, sidebar menjadi menu drawer |
| Tablet: 640–1023 px | Form dua kolom hanya untuk field pendek bila ruang cukup; dashboard menggunakan grid ringkas |
| Desktop: ≥ 1024 px | Sidebar tetap, dashboard multi-kolom, tabel dengan kolom inti |
| Desktop lebar: ≥ 1440 px | Konten tetap memiliki batas keterbacaan; ruang ekstra untuk panel detail dan tabel |

Breakpoint adalah keputusan awal dan perlu diuji pada perangkat yang digunakan karyawan serta tim IT.

### Mobile — Guest

- Beranda menampilkan dua action card secara vertikal.
- Form satu kolom.
- Label dan pesan error berada dekat field.
- Tombol utama mudah dijangkau dan tidak menutupi input.
- Nomor tiket tampil sebagai blok besar dengan tombol salin.
- Detail status menjadi urutan vertikal.
- Tidak ada horizontal scrolling pada halaman form atau konfirmasi.

### Mobile — Superadmin

- Sidebar berubah menjadi drawer dengan tombol menu aksesibel.
- Kartu metrik dua kolom bila cukup lebar, satu kolom bila tidak.
- Daftar tiket menggunakan kartu ringkas berisi nomor, judul, status, prioritas, PIC, dan waktu pembaruan.
- Filter berada dalam panel yang bisa dibuka, dengan jumlah filter aktif terlihat.
- Detail tiket satu kolom; panel prioritas/PIC/status diletakkan dekat bagian atas.
- Aksi penting tetap terlihat, tetapi tidak menutupi konten.
- Jangan menyembunyikan field atau tindakan penting hanya karena viewport sempit.

### Tablet

- Sidebar dapat dipersempit menjadi navigasi ringkas, tetapi label menu harus tersedia saat dibuka.
- Dashboard menggunakan grid dua kolom.
- Tabel mempertahankan kolom inti dan mengurangi metadata sekunder.
- Form admin dapat memakai dua kolom untuk field pendek; deskripsi dan catatan tetap full-width.

### Desktop

- Sidebar tetap dengan label.
- Tabel menjadi tampilan utama untuk pengelolaan banyak tiket.
- Detail dan form penanganan menggunakan dua kolom.
- Filter tampil di atas tabel; filter tambahan boleh berada di panel.
- Header tidak bertambah tinggi hanya untuk dekorasi atau informasi yang jarang digunakan.

## 10. Accessibility

Target desain: **WCAG 2.2 Level AA** sebagai standar kerja. Kepatuhan akhir harus diuji pada implementasi, bukan diasumsikan hanya dari mockup.

### 10.1 Kontras warna

Minimum kontras:
- Teks biasa: **4.5:1** terhadap latar.
- Teks besar: **3:1**.
- Komponen UI, border penting, dan indikator grafis yang diperlukan: **3:1** terhadap warna di sekitarnya.
- Jangan mengandalkan warna saja untuk status, prioritas, error, atau keberhasilan.

Warna palet di atas adalah kandidat desain; setiap kombinasi foreground/background harus diuji. Teks putih di atas navy `#174A8B` lebih cocok untuk tombol primer daripada teks putih di atas amber terang. Jangan memakai teks putih pada semua warna status secara otomatis.

### 10.2 Focus order dan keyboard navigation

Urutan fokus mengikuti urutan visual dan urutan tugas:
1. Header/navigasi utama.
2. Judul halaman dan instruksi penting.
3. Form atau kontrol pencarian.
4. Hasil atau konten utama.
5. Aksi utama.
6. Tautan bantuan dan footer.

Persyaratan:
- Semua tombol, link, input, dropdown, modal, dan navigasi dapat digunakan dengan keyboard.
- `Tab` bergerak maju, `Shift + Tab` mundur.
- `Enter` mengaktifkan link/tombol dan mengirim form ketika sesuai.
- `Space` mengaktifkan tombol dan kontrol pilihan yang relevan.
- `Escape` menutup modal atau menu overlay jika aman.
- Focus indicator terlihat jelas, bukan hanya perubahan warna tipis.
- Setelah submit form gagal, fokus diarahkan ke ringkasan error atau field error pertama.
- Setelah modal dibuka, fokus masuk ke modal; setelah ditutup, fokus kembali ke pemicu.
- Jangan membuat keyboard trap kecuali pada pola dialog yang membatasi fokus dan menyediakan jalan keluar.

### 10.3 Label, semantik, dan ARIA

- Gunakan elemen semantik untuk heading, form, tombol, link, tabel, dan navigasi.
- Setiap input mempunyai label programatis, bukan hanya placeholder.
- Hubungkan error/help text dengan field menggunakan `aria-describedby`.
- Tandai field wajib dengan atribut yang sesuai dan teks terlihat.
- Gunakan `aria-invalid="true"` pada field yang gagal validasi.
- Toast keberhasilan dapat menggunakan `role="status"` atau live region yang sesuai.
- Error kritis yang memerlukan perhatian dapat menggunakan `role="alert"` secara selektif.
- Tabel harus memiliki header kolom yang benar dan label untuk aksi yang tidak memiliki teks terlihat.
- Ikon dekoratif diabaikan screen reader; ikon bermakna harus memiliki nama aksesibel.
- Status badge harus terbaca sebagai teks yang jelas.
- Dialog harus mempunyai nama aksesibel, manajemen fokus, dan tombol tutup yang jelas.

### 10.4 Formulir dan pesan error

- Tunjukkan error secara tekstual: “Pilih kategori tiket” lebih baik daripada sekadar border merah.
- Jangan menghapus input saat validasi gagal.
- Jangan meminta pengguna mengingat informasi dari halaman sebelumnya tanpa alasan.
- Deskripsi kendala menyediakan petunjuk konkret, misalnya “Apa yang terjadi? Sejak kapan? Apa dampaknya?”
- Jangan menjadikan batas waktu atau animasi sebagai satu-satunya cara menyampaikan informasi.
- Pastikan zoom browser hingga 200% tetap memungkinkan penggunaan dan pembacaan konten tanpa kehilangan fungsi penting.

### 10.5 Tabel, dashboard, dan status

- Dashboard tidak boleh menyampaikan arti metrik melalui warna saja.
- Setiap grafik perlu judul dan ringkasan tekstual yang menjelaskan pola utama.
- Pengguna keyboard harus dapat mencapai search, filter, sorting, pagination, dan tindakan tiket.
- Pada tampilan mobile, kartu tiket mempertahankan urutan informasi penting yang sama dengan tabel desktop.
- Status dan prioritas harus memiliki teks, bukan hanya titik warna.
- Informasi sensitif tidak boleh menjadi aksesibel hanya karena elemen visualnya disembunyikan; aturan akses harus ditegakkan pada data yang diberikan ke UI.

## Keputusan desain yang harus dikunci sebelum implementasi

| Keputusan | Rekomendasi awal | Validasi yang diperlukan |
|---|---|---|
| Identitas visual | Navy dan netral, tanpa mengklaim sebagai brand resmi | Logo dan panduan merek perusahaan |
| Kategori tiket | Dropdown dengan daftar kategori PRD | Kategori final dari tim IT |
| Status tiket | Open → Assigned → In Progress → Waiting → Resolved → Closed | Definisi status dan transisi yang benar |
| PIC | Input atau dropdown berdasarkan ketersediaan daftar resmi | Apakah nama PIC diambil dari data master |
| Guest status lookup | Tampilkan hanya ringkasan yang aman | Data yang boleh dilihat tanpa login |
| Riwayat perubahan | Timeline yang mencatat aktor dan waktu | Apakah history table masuk MVP |
| Catatan penanganan | Bedakan catatan internal dan ringkasan aman untuk Guest | Apakah komentar dipisahkan berdasarkan visibilitas |
| Lokasi pelapor | Field lokasi/lantai | Format dan daftar lokasi aktual |
| Penutupan tiket | Minta informasi penyelesaian sebelum Closed | Aturan penutupan oleh tim IT |
| Target aksesibilitas | WCAG 2.2 AA | Pengujian implementasi dan perangkat nyata |

## Definition of ready — sebelum satu baris kode ditulis

Implementasi belum layak dimulai sampai artefak desain berikut tersedia dan direview:

- [ ] Design brief ini disetujui atau dikoreksi oleh mentor/Bagian IT.
- [ ] Alur Guest dan Superadmin disetujui, termasuk skenario gagal.
- [ ] Wireframe semua screen MVP tersedia.
- [ ] Design tokens disusun sebagai variables di Figma.
- [ ] Component library mencakup state default, focus, error, loading, disabled, dan success.
- [ ] Aturan informasi yang boleh dilihat Guest telah disepakati.
- [ ] Definisi status dan transisi tiket telah dikonfirmasi.
- [ ] Responsive layout mobile, tablet, dan desktop telah ditinjau.
- [ ] Kontras, keyboard navigation, label, dan error handling telah diperiksa.
- [ ] Field form, aturan validasi, serta kebutuhan riwayat cocok dengan PRD dan model data.
- [ ] Acceptance criteria untuk setiap journey telah disepakati.
- [ ] Seluruh keputusan yang belum pasti ditandai sebagai asumsi, bukan dianggap sebagai fakta proses kerja.

## Kesimpulan desain

Bangun pengalaman Guest yang singkat, jelas, dan aman; bangun pengalaman Superadmin yang berorientasi pada antrean kerja, status, penanggung jawab, dan riwayat. Jangan mulai dari grafik atau pemilihan framework. Mulailah dari wireframe alur utama, validasi proses bersama mentor, lalu tetapkan komponen dan state sebelum handoff ke developer.
