# Jilcord

[![Jilcord checks](https://github.com/zilfa-syh/Jilcord/actions/workflows/checks.yml/badge.svg)](https://github.com/zilfa-syh/Jilcord/actions/workflows/checks.yml)

Jilcord adalah aplikasi komunikasi komunitas berbasis web. Anggota dapat berdiskusi di kanal teks, bergabung ke ruang suara, serta mengirim pesan pribadi dan menelepon teman langsung dari browser.

[Instalasi](#instalasi) · [Menjalankan aplikasi](#menjalankan-aplikasi) · [Pengujian](#pengujian) · [Pemecahan masalah](#pemecahan-masalah) · [Panduan pengembangan](docs/pengembangan.md)

## Fitur

| Area | Yang tersedia |
| --- | --- |
| Akun | Pendaftaran, verifikasi email, pemulihan kata sandi, dan pengaturan profil |
| Komunitas | Kanal, undangan, peran pemilik dan admin, pengelolaan anggota, serta pemblokiran akses komunitas |
| Obrolan | Pesan real-time, pencarian riwayat per kanal, balasan, reaksi, sematan, edit, hapus, indikator mengetik, dan status baca |
| Sosial | Pertemanan, pesan langsung (DM), grup pribadi hingga 10 orang, blokir pengguna, dan notifikasi |
| Suara dan video | Panggilan suara pribadi antarteman dan ruang suara hingga 4 orang per kanal. LiveKit opsional menambahkan kamera, berbagi layar, dan ruang media grup pribadi. |

## Teknologi

- **Backend** — Go 1.27.5 dan Laravel for Go v0.5.0.
- **Frontend** — Inertia v3, React 19, TypeScript, Tailwind CSS 4, dan Vite+.
- **Data** — SQLite untuk instalasi sederhana atau PostgreSQL 17 melalui Docker Compose.
- **Komunikasi** — Laravel Echo dan Reverb untuk WebSocket, WebRTC untuk suara antarbrowser, serta LiveKit opsional untuk media kanal dan grup.

## Deploy ke VPS

Untuk VPS Linux dengan Docker Engine dan Docker Compose, pilih perintah sesuai pengaturan DNS:

```bash
# Domain diarahkan ke IP VPS, HTTPS dikelola Caddy
bash deploy.sh domain chat.example.com

# Atau gunakan named tunnel dari Cloudflare
bash deploy.sh tunnel chat.example.com
```

Keduanya membangun aplikasi, menyiapkan PostgreSQL, menjalankan migrasi, dan memulai worker serta Reverb. Setelah mengambil revisi baru, jalankan `bash deploy.sh update`. Konfigurasi token, email produksi, backup dan pemulihan tersedia di [panduan deploy VPS](docs/deploy.md).

## Instalasi

Siapkan Git, Go 1.27.5 atau terbaru, Node.js 24, npm, dan OpenSSL untuk membuat kunci Reverb. Perintah di bawah menggunakan Bash. Untuk PostgreSQL lokal, siapkan juga Docker Compose.

### 1. Unduh proyek dan pasang dependensi

Jika sudah membuka repositori di GitHub Codespaces, lewati dua perintah pertama.

```bash
git clone https://github.com/zilfa-syh/Jilcord.git
cd Jilcord
go mod download
npm ci
test -f .env || cp .env.example .env
```

Pada instalasi baru, jalankan perintah berikut **hanya jika `APP_KEY` masih kosong**. Pertahankan kunci yang sudah digunakan oleh instalasi lama.

```bash
go run . key:generate
```

### 2. Aktifkan chat real-time dan panggilan

Jalankan `openssl rand -hex 32` dua kali. Gunakan hasil pertama untuk `REVERB_APP_KEY` dan hasil kedua untuk `REVERB_APP_SECRET`. Sesuaikan entri yang sudah ada di `.env` sebelum membangun frontend.

```dotenv
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=jilcord
REVERB_APP_KEY=<hasil-pertama>
REVERB_APP_SECRET=<hasil-kedua>
REVERB_HOST=127.0.0.1
REVERB_PORT=8080
REVERB_SCHEME=http
VITE_REVERB_APP_KEY="${REVERB_APP_KEY}"
```

> [!IMPORTANT]
> Ganti kedua penanda di atas dengan nilai acak yang berbeda. Semua variabel berawalan `VITE_` dapat dibaca browser. Simpan `APP_KEY`, `REVERB_APP_SECRET`, dan kredensial database di luar Git.

### 3. Pilih satu database

**SQLite** sudah menjadi pilihan bawaan di [`.env.example`](.env.example). Biarkan `DATABASE_URL=sqlite:storage/database.sqlite`, lalu jalankan migrasi.

```bash
go run . migrate
```

**PostgreSQL 17** dapat disiapkan dengan [`postgres.sh`](postgres.sh). Skrip ini menjalankan kontainer lokal, membuat kredensial di `.env.postgres`, dan menjalankan migrasi.

```bash
bash postgres.sh
```

Agar semua terminal menggunakan PostgreSQL, salin baris `DATABASE_URL` dari `.env.postgres` ke `.env` untuk menggantikan baris SQLite. Jika menggunakan server PostgreSQL sendiri, atur `DATABASE_URL` untuk server tersebut lalu jalankan `go run . migrate`.

Mengganti koneksi tidak memindahkan akun atau pesan lama. Lihat [panduan PostgreSQL](docs/pengembangan.md#postgresql-17-di-codespaces) untuk pilihan port dan cara menjalankan PostgreSQL tanpa mengubah `.env`.

## Menjalankan aplikasi

Bangun aset setelah mengatur `.env`.

```bash
npm run build
```

Jalankan ketiga proses berikut di **terminal terpisah** dari direktori proyek.

| Proses | Perintah |
| --- | --- |
| Server aplikasi | `go run .` |
| Worker antrean | `go run . queue:work --sleep=1` |
| Server WebSocket | `go run . reverb:start --host 127.0.0.1` |

Buka [localhost:8000](http://localhost:8000). Di **GitHub Codespaces**, buka tab **Ports** dan pilih alamat HTTPS untuk port **8000**. Dengan aset hasil build, aplikasi meneruskan WebSocket ke Reverb secara internal. Port database dan Reverb dapat tetap privat.

Saat mengembangkan UI, gunakan `npm run dev` untuk menjalankan server aplikasi, worker, dan Vite sekaligus. Jalankan Reverb di terminal kedua. Di Codespaces, pastikan port Vite **5173** juga tersedia.

### Mencoba Jilcord

1. Daftarkan dua akun di profil browser terpisah. Pada konfigurasi lokal, email verifikasi muncul di log worker. Rahasiakan tautan yang tercantum di log.
2. Buat komunitas dengan akun pertama dan gunakan undangannya untuk bergabung dari akun kedua.
3. Buka kanal yang sama, kirim pesan, lalu masuk ke ruang suara dan izinkan mikrofon.
4. Untuk panggilan pribadi, tambahkan teman melalui nama pengguna, terima permintaannya, lalu pilih ikon telepon di DM. Undangan tampil saat penerima membuka komunitas atau **Teman dan pesan**.

### Batasan suara dan privasi

Panggilan memerlukan HTTPS atau localhost. Koneksi WebRTC langsung dapat memperlihatkan alamat IP kepada peserta lain. Pemblokiran di DM tidak mencegah anggota komunitas bergabung ke ruang suara yang sama.

Untuk suara antarjaringan, siapkan relay TURN yang bisa dijangkau kedua perangkat. STUN membantu menemukan koneksi langsung yang memungkinkan. Untuk kamera dan berbagi layar di kanal atau grup pribadi, gunakan LiveKit. Lihat [konfigurasi suara antarjaringan](docs/pengembangan.md#suara-antarjaringan) dan [panduan LiveKit](docs/pengembangan.md#media-dengan-livekit).

## Pengujian

```bash
go vet ./...
go test -count=1 ./...
go test -race ./...
npm run types:check
npm run check
npm run build
```

Gunakan database sementara untuk tes browser karena skenarionya membuat akun dan komunitas. [Panduan pengujian](docs/pengembangan.md#pengujian) menjelaskan cara menjalankan Playwright. [GitHub Actions](.github/workflows/checks.yml) juga menguji lima permintaan masuk bersamaan ke ruang berkapasitas empat peserta di PostgreSQL.

## Struktur proyek

| Lokasi | Isi |
| --- | --- |
| [`bootstrap/app.go`](bootstrap/app.go) | Konfigurasi aplikasi dan registrasi layanan |
| [`routes/`](routes/) | Rute HTTP dan otorisasi kanal WebSocket |
| [`handlers/`](handlers/) dan [`models/`](models/) | Penanganan permintaan, data, dan izin akses |
| [`database/`](database/) | Migrasi, factory, dan seeder |
| [`resources/js/`](resources/js/) | Halaman Inertia, komponen React, dan koneksi real-time |
| [`tests/`](tests/) | Tes fitur Go dan skenario browser Playwright |

## Pemecahan masalah

| Gejala | Yang perlu diperiksa |
| --- | --- |
| Halaman gagal memuat aset | Jalankan `npm run build` atau pastikan Vite aktif saat memakai `npm run dev`. |
| Pesan baru muncul setelah halaman dimuat ulang | Periksa Reverb, worker, dan kesesuaian kunci publik. Bangun ulang aset setelah mengubah variabel `VITE_`. |
| Akun tidak terlihat setelah beralih database | Periksa `DATABASE_URL` di setiap terminal dan mulai ulang proses setelah mengubah `.env`. |
| Ruang suara masih penuh setelah tab tertutup | Tunggu hingga 30 detik sejak pembaruan sesi terakhir, lalu coba lagi. |
| Mikrofon tidak aktif | Gunakan HTTPS atau localhost dan periksa izin mikrofon di browser serta sistem operasi. |

## Lisensi

Lihat [Lisensi MIT](LICENSE.md) yang disertakan dalam repositori.
