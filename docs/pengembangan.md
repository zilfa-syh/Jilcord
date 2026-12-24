# Menjalankan Jilcord

Gunakan Go 1.27 dan Node.js 24. Jalankan semua perintah dari direktori proyek.

## Instalasi baru

```bash
test -f .env || cp .env.example .env
npm ci
```

Jalankan `go run . key:generate` sekali jika `APP_KEY` kosong. Pertahankan kunci lama pada instalasi yang sudah memiliki data. SQLite lokal menggunakan `storage/database.sqlite`. Untuk PostgreSQL, atur `DATABASE_URL` ke URL database milik aplikasi sebelum migrasi.

Untuk obrolan langsung, atur `BROADCAST_CONNECTION=reverb` dan `REVERB_APP_ID=jilcord` di `.env`. Isi `REVERB_APP_KEY` dan `REVERB_APP_SECRET` dengan dua nilai acak yang berbeda. Gunakan `openssl rand -hex 32` untuk menghasilkan masing-masing nilai. Hanya kunci publik yang boleh memiliki awalan `VITE_`. Untuk jaringan lokal gunakan `REVERB_HOST=127.0.0.1`, port 8080 dan skema HTTP. Browser mengikuti hostname, port, dan protokol halaman saat membuka WebSocket. Laravel meneruskan koneksi ke Reverb secara internal. Untuk aset hasil build, cukup teruskan port aplikasi. Proxy HTTPS harus mendukung WebSocket dan mempertahankan host serta protokol asli. Header penerusan dipercaya dari loopback saja. Di Codespaces, URL bawaan aplikasi dan Vite mengikuti nama Codespace. Tetapkan `APP_URL` publik untuk produksi dan proses di luar permintaan HTTP.

```bash
go run . migrate
npm run build
```

## Pengembangan

Jalankan `laravel dev` dan `laravel reverb:start --host 127.0.0.1` di terminal terpisah. Alternatif dengan aset hasil build, jalankan tiga proses terpisah berikut.

```bash
go run .
go run . queue:work --sleep=1
go run . reverb:start --host 127.0.0.1
```

Buka port aplikasi (8000) melalui panel Ports di Codespaces atau alamat server lokal. Buat dua akun dengan profil browser terpisah untuk mencoba undangan. Pada konfigurasi lokal, email ditulis ke log worker. Jangan membagikan log yang memuat tautan verifikasi atau reset. Bangun ulang aset setelah mengubah variabel Vite.

## Pengujian

```bash
npm run types:check
npm run check
npm run build
go vet ./...
go test ./...
go test -race ./...
```

Gunakan database PostgreSQL khusus pengujian dengan izin pembuatan database untuk pengujian konkurensi. Laravel Go menyiapkan salinan database untuk tes fitur.

Tes browser membuat akun dan komunitas pada server yang sedang berjalan. Gunakan database sementara terpisah dari data pengembangan. Pastikan ketiga proses berjalan dengan konfigurasi yang sama dan port 8000 serta 8080 tersedia.

```bash
npx playwright install --with-deps chromium
JILCORD_E2E=1 npx playwright test tests/e2e
```

## Pertemanan dan pesan

Dari halaman komunitas, buka **Teman dan pesan** atau kunjungi `/social`. Untuk mencoba DM, buat dua akun terpisah, kirim permintaan dengan nama pengguna, lalu terima dari akun kedua. Untuk membuat grup, pilih 2–9 teman. Daftar percakapan memuat hingga 100 entri termasuk percakapan aktif. Pesan dipaginasi per 50 entri. Panel notifikasi menampilkan 50 pemberitahuan terbaru.

Pemblokiran mengakhiri pertemanan dan mencegah pesan langsung baru. Di grup, pesan baru dari salah satu pihak tidak dikirim ke pihak lainnya. Daftar penerima dicatat saat kirim sehingga membuka blokir tidak menampilkan pesan yang sebelumnya ditahan. Riwayat yang sudah terkirim tetap terlihat. Aturan ini berlaku pada DM dan grup pribadi. Kanal komunitas tetap mengikuti izin keanggotaan.

Kanal komunitas mendukung balasan, delapan reaksi dan hingga 50 sematan per kanal. Pemilik dan admin dapat mengelola sematan. Notifikasi pribadi memakai channel privat `users.{id}`. Sinyal WebSocket tidak memuat isi pesan dan setiap pembaruan mengambil ulang data melalui sesi HTTP.

### Status baca notifikasi

Di **Teman dan pesan**, buka ikon lonceng. Tandai satu notifikasi atau pilih **Tandai semua dibaca**. Panel dan percakapan aktif tetap terbuka. Tindakan massal mencakup semua notifikasi akun, termasuk yang lebih lama dari 50 entri yang ditampilkan. Menandai notifikasi tidak mengubah status baca pesan di percakapan.

Panel mengirim `POST /notifications/{notification}/read` untuk satu entri atau `POST /notifications/read` untuk semuanya. Dengan header `Accept: application/json`, permintaan yang berhasil mengembalikan HTTP 204, termasuk saat diulang. ID yang tidak ditemukan atau milik akun lain menghasilkan HTTP 404. Perubahan status dikirim sebagai sinyal `social.changed` ke kanal privat pemilik.
