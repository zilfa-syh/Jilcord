# Menjalankan Jilcord

Gunakan Go 1.27.5 atau terbaru dan Node.js 24. Jalankan semua perintah dari direktori proyek.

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

Gunakan HTTPS atau localhost dan aktifkan Reverb sesuai bagian instalasi. Dari DM teman, pilih **Mulai panggilan suara**. Undangan tampil di komunitas atau **Teman dan pesan** selama panggilan masih menunggu jawaban. Pilih **Terima panggilan**, lalu izinkan mikrofon pada kedua perangkat. Setelah terhubung, tombol mikrofon mengatur mute.

Gunakan **Aktifkan notifikasi panggilan** untuk mengizinkan pemberitahuan desktop pada browser yang mendukungnya. Pemberitahuan desktop ditampilkan jika tab Jilcord masih terbuka di latar belakang.

Sinyal panggilan pribadi dikirim melalui kanal privat Reverb. Undangan yang terlewat dapat dimuat ulang selama 30 detik dan hanya dapat diterima oleh satu tab. Audio WebRTC memakai jalur langsung atau relay TURN sesuai konektivitas. Jalur langsung dapat memperlihatkan alamat IP kepada lawan bicara.

## Suara antarjaringan

Untuk panggilan DM dan ruang suara kanal WebRTC, Jilcord dapat memberikan konfigurasi ICE kepada pengguna yang sudah masuk. Isi `STUN_URLS` dan `TURN_URLS` sebagai daftar URL yang dipisahkan koma. Relay TURN diperlukan jika jaringan peserta memblokir jalur langsung. Contoh konfigurasi server Jilcord:

```dotenv
STUN_URLS=stun:relay.example.com:3478
TURN_URLS=turn:relay.example.com:3478?transport=udp,turns:relay.example.com:5349?transport=tcp
TURN_AUTH_SECRET=<rahasia-yang-sama-dengan-server-TURN>
```

Pada coturn, gunakan `use-auth-secret` dengan `static-auth-secret` yang sama. Jilcord memberikan kredensial relay sementara setelah login. Simpan rahasia di server dan mulai ulang Jilcord setelah mengubahnya. Konfigurasi lama `VITE_STUN_URL` masih berfungsi untuk STUN jika `STUN_URLS` kosong. Pastikan DNS, port listener, dan rentang port relay dapat dijangkau perangkat peserta. Untuk teman yang mengakses Jilcord lewat Codespaces, gunakan relay publik dengan autentikasi. Port aplikasi Codespaces hanya meneruskan lalu lintas web. [Dokumentasi coturn](https://github.com/coturn/coturn/wiki/turnserver)

Grup pribadi memakai LiveKit dan pengaturan ICE/TURN milik LiveKit. Jika URL LiveKit memakai loopback, hanya browser di mesin yang sama yang dapat mengaksesnya. Untuk grup lintas jaringan, gunakan URL LiveKit publik yang aman dan siapkan jalur medianya.

Tes Chromium pada bagian pengujian memakai mikrofon simulasi di dua sesi terpisah. Tes memeriksa penerimaan audio dua arah, mute, dan pelepasan mikrofon setelah panggilan berakhir.

## Ruang suara komunitas

Tanpa LiveKit, setiap kanal teks memiliki ruang suara WebRTC langsung untuk **maksimal empat anggota**. Gunakan HTTPS atau localhost dan Reverb seperti pada panggilan pribadi. Jalankan migrasi dan bangun ulang aset setelah memperbarui aplikasi.

```bash
go run . migrate
npm run build
```

Buka kanal yang sama dari dua akun anggota komunitas, masuk ke ruang suara, dan izinkan mikrofon. Periksa daftar peserta dan indikator bicara, lalu coba bisukan mikrofon dan keluar dari ruang. Berpindah kanal mengakhiri sesi suara.

Izin mengikuti keanggotaan komunitas. Anggota lain di kanal dapat bergabung selama ada tempat, termasuk pengguna yang diblokir di DM. Koneksi audio langsung antarbrowser dapat memperlihatkan alamat IP kepada peserta lain. Setiap peserta membuat hingga tiga koneksi WebRTC. Pengaturan STUN dan keterbatasan TURN pada panggilan pribadi juga berlaku di sini.

Browser memperbarui kehadiran setiap 8 detik. Jika tab tertutup tanpa sempat mengirim permintaan keluar, sesi kedaluwarsa setelah 30 detik sejak pembaruan terakhir. Server memeriksa keanggotaan dan sesi saat meneruskan sinyal WebRTC. Audio tidak disimpan di tabel sesi.

Untuk menguji kapasitas, gunakan server lokal dengan database PostgreSQL khusus tes yang baru dimigrasikan. Jalankan `JILCORD_ROOM_CAPACITY=1 npx playwright test tests/e2e/capacity.spec.ts` secara terpisah dari tes obrolan karena skenario ini memakai kuota lima pendaftaran per menit. Tes mengirim lima permintaan masuk bersamaan, memeriksa bahwa empat diterima, lalu mencoba kembali setelah satu peserta keluar. GitHub Actions menjalankannya dengan PostgreSQL sementara.

## Media dengan LiveKit

Untuk pengembangan, jalankan LiveKit dan browser di mesin yang sama. Siapkan Docker Compose dan OpenSSL, lalu jalankan migrasi dan bangun aset seperti biasa.

```bash
go run . migrate
npm run build
bash media.sh go run .
```

Skrip membuat kredensial lokal di `.env.media`, menyalakan kontainer LiveKit, dan meneruskan konfigurasi tersebut ke server Jilcord. Jalankan worker dan Reverb di terminal terpisah seperti biasa. Buka aplikasi melalui `http://127.0.0.1:8000`. Dari kanal atau grup pribadi, masuk ke ruang media dari panel akun. Kamera dan berbagi layar dapat dinyalakan setelah bergabung. Berbagi layar mengirim video tanpa audio sistem. DM tetap memakai jalur panggilan suara WebRTC langsung.

Compose memakai port loopback untuk sinyal dan media. Gunakan instans LiveKit tersendiri untuk tiap database Jilcord karena nama ruang berasal dari ID di database. Untuk akses jarak jauh, atur `LIVEKIT_URL` ke alamat `wss://` yang dapat dijangkau browser dan server Jilcord, lalu siapkan jalur WebRTC untuk peserta. Penerusan port aplikasi saja belum cukup. Atur `LIVEKIT_API_KEY` dan `LIVEKIT_API_SECRET` pada server. Pertahankan `room.auto_create: false` agar token yang masih berlaku tidak dapat membuka kembali ruang yang ditutup setelah perubahan akses. Lihat [panduan deployment LiveKit](https://docs.livekit.io/transport/self-hosting/deployment/).

Saat keanggotaan kanal dicabut atau pemblokiran memengaruhi grup pribadi, Jilcord menutup ruang lama. Peserta yang masih memiliki akses dapat bergabung kembali. Jika LiveKit gagal menutup ruang, perubahan akses dibatalkan dan permintaan mengembalikan HTTP 503. Pencabutan sesi akun dari perangkat lain menghentikan penerbitan token baru untuk sesi tersebut, sementara koneksi media yang sudah aktif dapat berlanjut. Hentikan sesi media aktif sebelum mengganti atau menonaktifkan konfigurasi LiveKit.

Dengan LiveKit aktif pada server Jilcord yang menggunakan database sementara, jalankan tes media Chromium berikut.

```bash
JILCORD_MEDIA_E2E=1 npx playwright test tests/e2e/media.spec.ts
```

Untuk menghentikan LiveKit lokal, jalankan `docker compose -p jilcord-media -f compose.media.yaml --env-file .env.media stop`.
