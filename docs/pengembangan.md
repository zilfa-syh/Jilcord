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

## PostgreSQL 17 di Codespaces

Jalankan `bash postgres.sh` setelah instalasi. Skrip ini memerlukan Docker Compose dan OpenSSL. Skrip menyiapkan PostgreSQL lokal di 127.0.0.1, membuat kredensial acak di `.env.postgres` saat pertama kali dijalankan, menunggu database siap, lalu menjalankan migrasi. Bila port 5432 sudah dipakai, gunakan `JILCORD_PG_PORT=55432 bash postgres.sh` saat pertama kali menyiapkan database.

Untuk menjalankan semua proses pengembangan dengan PostgreSQL di satu terminal:

```bash
bash postgres.sh npm run dev
```

Jalankan Reverb di terminal kedua dengan `bash postgres.sh go run . reverb:start --host 127.0.0.1`. Untuk menjalankan tes, gunakan `bash postgres.sh go test -count=1 ./...`. Agar permanen, salin baris DATABASE_URL dari `.env.postgres` ke `.env` lokal menggantikan baris SQLite. Simpan kedua berkas itu secara privat. Peralihan database tidak memindahkan akun atau isi obrolan dari SQLite.

Hentikan database dengan `docker compose --env-file .env.postgres stop postgres`. Volume data tetap tersimpan. Pertahankan `.env.postgres` selama volume dipakai. Skrip ini khusus pengembangan lokal.

## Panggilan suara pribadi

Gunakan HTTPS atau localhost, aktifkan Reverb sesuai bagian instalasi, lalu buka **Teman dan pesan** di dua akun yang sudah berteman. Buka DM dan pilih **Mulai panggilan suara**. Penerima harus berada di halaman sosial untuk menerima undangan. Pilih **Terima panggilan**, lalu izinkan mikrofon pada kedua perangkat. Setelah terhubung, tombol mikrofon mengatur mute. Mengakhiri panggilan atau berpindah percakapan melepaskan mikrofon.

Sinyal panggilan dikirim melalui kanal privat Reverb. Audio mengalir langsung antarbrowser melalui WebRTC. Koneksi langsung dapat memperlihatkan alamat IP kepada lawan bicara. Gunakan satu tab per akun. Panggilan grup dan video belum tersedia.

Secara bawaan tidak ada server ICE eksternal. Untuk jaringan berbeda, isi `VITE_STUN_URL` dengan URL STUN tepercaya lalu mulai ulang Vite atau jalankan ulang build. Variabel Vite dapat dibaca oleh browser, jadi jangan masukkan rahasia. Jaringan yang memerlukan relay TURN belum didukung.

Tes Chromium pada bagian pengujian memakai mikrofon simulasi di dua sesi terpisah. Tes memeriksa penerimaan audio dua arah, mute, dan pelepasan mikrofon setelah panggilan berakhir.

## Ruang suara komunitas

Setiap kanal teks memiliki ruang suara untuk **maksimal empat anggota**. Gunakan HTTPS atau localhost dan Reverb seperti pada panggilan pribadi. Jalankan migrasi dan bangun ulang aset setelah memperbarui aplikasi.

```bash
go run . migrate
npm run build
```

Buka kanal yang sama dari dua akun anggota komunitas, masuk ke ruang suara, dan izinkan mikrofon. Periksa daftar peserta dan indikator bicara, lalu coba bisukan mikrofon dan keluar dari ruang. Berpindah kanal mengakhiri sesi suara.

Izin mengikuti keanggotaan komunitas. Anggota lain di kanal dapat bergabung selama ada tempat, termasuk pengguna yang diblokir di DM. Koneksi audio langsung antarbrowser dapat memperlihatkan alamat IP kepada peserta lain. Setiap peserta membuat hingga tiga koneksi WebRTC. Pengaturan STUN dan keterbatasan TURN pada panggilan pribadi juga berlaku di sini.

Browser memperbarui kehadiran setiap 8 detik. Jika tab tertutup tanpa sempat mengirim permintaan keluar, sesi kedaluwarsa setelah 30 detik sejak pembaruan terakhir. Server memeriksa keanggotaan dan sesi saat meneruskan sinyal WebRTC. Audio tidak disimpan di tabel sesi.

Untuk menguji kapasitas, gunakan server lokal dengan database PostgreSQL khusus tes yang baru dimigrasikan. Jalankan `JILCORD_ROOM_CAPACITY=1 npx playwright test tests/e2e/capacity.spec.ts` secara terpisah dari tes obrolan karena skenario ini memakai kuota lima pendaftaran per menit. Tes mengirim lima permintaan masuk bersamaan, memeriksa bahwa empat diterima, lalu mencoba kembali setelah satu peserta keluar. GitHub Actions menjalankannya dengan PostgreSQL sementara.
