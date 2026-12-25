# Menjalankan Jilcord pada satu server

Gunakan checkout Jilcord pada host Linux yang memiliki disk persisten, Bash, Git, OpenSSL, `flock` (util-linux), Docker Engine dan plugin Docker Compose v2 yang mendukung `up --wait`. Akun operator perlu akses ke daemon Docker. Image dibangun dari source pada server sehingga host memerlukan ruang build serta akses ke registry, modul Go dan npm. [Instal Docker Engine dan Compose](https://docs.docker.com/engine/install/ubuntu/).

```sh
git clone https://github.com/zilfa-syh/Jilcord.git
cd Jilcord
docker info >/dev/null
docker compose version
```

Contoh di bawah memakai `chat.example.com`. Ganti dengan hostname milikmu dan pilih satu cara publikasi. Konfigurasi produksi berada di `deploy/.env`. Simpan salinan terenkripsi beserta backup data. Pertahankan `APP_KEY`, kredensial database, dan kunci Reverb ketika memperbarui aplikasi.

## Domain langsung dengan Caddy

1. Buat record A ke IPv4 publik server. Tambahkan AAAA hanya jika IPv6 juga dapat mencapai server. Untuk koneksi langsung, gunakan record DNS tanpa proxy.
2. Teruskan TCP 80 dan 443 ke server. Pastikan kedua port tersedia untuk Caddy. Caddy menerbitkan dan memperbarui sertifikat serta mengalihkan HTTP ke HTTPS. Pertahankan volume data Caddy agar sertifikat tetap tersedia saat restart. [HTTPS otomatis di Caddy](https://caddyserver.com/docs/automatic-https).
3. Siapkan konfigurasi, atur email seperti di bawah, lalu jalankan dari direktori checkout.

```sh
bash deploy.sh init domain chat.example.com
# Edit deploy/.env untuk email dan layanan opsional.
bash deploy.sh domain chat.example.com
```

## Named Cloudflare Tunnel

Gunakan opsi ini untuk host di balik NAT. Connector membutuhkan akses keluar ke jaringan Cloudflare pada port 7844 (UDP untuk QUIC atau TCP untuk HTTP/2), serta DNS yang berfungsi. Siapkan zona domain pada akun Cloudflare. [Membuat tunnel melalui dashboard](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/get-started/create-remote-tunnel/).

1. Pada dashboard Cloudflare pilih **Networking → Tunnels**, buat tunnel bernama, lalu pilih connector `cloudflared` yang dikelola melalui dashboard. Ambil token tunnel dari langkah pemasangan connector. Compose menjalankan connector pada server.
2. Tambahkan **Published application route** untuk `chat.example.com`. Pilih layanan **HTTP** dengan URL **app:8000**. Nama `app` berasal dari jaringan Compose yang dipakai connector. Pertahankan header Host publik agar permintaan, formulir, dan koneksi WebSocket memakai origin yang sama.
3. Jalankan konfigurasi awal, tempel token pada prompt tersembunyi installer, atur email, lalu jalankan layanan.

```sh
bash deploy.sh init tunnel chat.example.com
# Edit deploy/.env untuk email dan layanan opsional.
bash deploy.sh tunnel chat.example.com
```

Pada dashboard, cek status tunnel **Healthy**, hostname, dan record DNS yang dibuat untuk tunnel. Aktifkan **Always Use HTTPS** pada zona jika semua hostname zona siap memakai HTTPS, atau buat aturan redirect HTTP ke HTTPS khusus hostname Jilcord. Browser memakai HTTPS ke Cloudflare dan connector meneruskan HTTP melalui jaringan Compose. [Pengaturan WebSocket Cloudflare](https://developers.cloudflare.com/network/websockets/).

## Email, sesi dan koneksi real-time

Agar pengguna menerima tautan verifikasi dan reset sandi, verifikasi domain pengirim pada layanan email terlebih dahulu. Pada `deploy/.env` atur `MAIL_MAILER=resend`, `RESEND_API_KEY`, dan `MAIL_FROM_ADDRESS`. Dengan mailer `log`, tautan email masuk ke log privat worker. Sesudah mengubah konfigurasi aktif, jalankan `bash deploy.sh update`.

Compose membentuk `APP_URL` dari `PUBLIC_HOST` dengan skema HTTPS. Proxy tepi memiliki IP internal tetap dan aplikasi hanya memercayai header penerusan dari alamat yang dikonfigurasi. Jika mengubah jaringan Compose, sesuaikan alamat proxy dan `TRUSTED_PROXIES` bersama-sama. Port aplikasi, Reverb dan PostgreSQL hanya diperlukan di jaringan internal. Browser membuka `wss://chat.example.com/app/<kunci-publik>` melalui proxy yang sama seperti HTTPS. Jilcord meneruskan handshake tersebut ke Reverb. [Dukungan WebSocket Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).

Setelah pemasangan, jalankan `bash deploy.sh status` dan buka `https://chat.example.com/up` serta `/login`. Uji dengan dua akun anggota di dua sesi browser. Kirim pesan di kanal yang sama dan periksa apakah pesan masuk tanpa memuat ulang halaman. Di DevTools, koneksi WebSocket yang berhasil memiliki status 101. Jika halaman terbuka tetapi chat tidak tersinkron, periksa host publik, pengaturan WebSocket, worker, dan Reverb melalui `bash deploy.sh logs`. Jika Cloudflare mengembalikan 502, periksa tujuan layanan `http://app:8000` serta kesehatan kontainer aplikasi.

## Memperbarui versi

```sh
bash deploy.sh backup
git pull --ff-only
bash deploy.sh update
bash deploy.sh status
```

Gunakan `git pull --ff-only` pada checkout branch yang ingin diikuti. Untuk versi tertentu, checkout tag atau commit rilis yang sudah ditinjau. Perintah `update` membangun checkout saat ini dan mencadangkan database sebelum migrasi. Lakukan pembaruan pada jendela pemeliharaan. Jika migrasi atau startup gagal, periksa log serta status layanan sebelum mencoba lagi. Untuk kembali ke skema lama, pasangkan backup sebelum migrasi dengan revisi aplikasi pada saat backup.

## Backup dan pemulihan

`bash deploy.sh backup` menulis arsip PostgreSQL format custom ke `deploy/backups/` dan mencetak nama berkas. Salin arsip serta `deploy/.env` secara terpisah ke penyimpanan privat di luar server. Simpan juga data volume aplikasi jika berisi file pengguna, volume sertifikat Caddy bila digunakan, dan konfigurasi penyedia media eksternal. Arsip SQL memuat data privat termasuk isi pesan.

### Memulihkan instalasi di server pengganti

Gunakan host pemulihan dengan volume baru agar instalasi lama tetap tersedia. Untuk latihan, jalankan hanya PostgreSQL sampai pemeriksaan data selesai. Menjalankan connector kedua dengan token tunnel produksi dapat mengarahkan sebagian pengunjung ke host latihan.

1. Checkout revisi Jilcord yang sesuai dengan backup. Kembalikan file konfigurasi asli dengan izin terbatas, misalnya `install -m 600 /lokasi-aman/jilcord.env deploy/.env`. Siapkan salinan dump dari server asal.
2. Dari shell Bash di akar proyek, jalankan contoh berikut dengan mengganti lokasi dump. PostgreSQL akan membuat database kosong dari konfigurasi tersebut. Pemulihan berjalan sebagai satu transaksi.

```bash
dump_file=/lokasi-aman/jilcord-backup.dump
dc=(docker compose -p jilcord-prod --env-file deploy/.env -f deploy/compose.yaml)
"${dc[@]}" up -d --wait postgres
"${dc[@]}" exec -T postgres sh -ec 'exec pg_restore --single-transaction --exit-on-error --no-owner --no-privileges -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "$dump_file"
"${dc[@]}" exec -T postgres sh -ec 'exec psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT count(*) FROM users"'
```

3. Bandingkan jumlah akun dengan catatan waktu backup dan periksa sampel data yang berwenang kamu akses. Kembalikan file dari volume aplikasi jika diperlukan. Untuk pengalihan produksi, hentikan penulisan pada server lama, pulihkan dump terakhir pada target kosong dan lakukan pengecekan ulang. Alihkan DNS untuk mode domain, atau hentikan connector lama sebelum mengaktifkan connector pengganti untuk mode tunnel.
4. Jalankan `bash deploy.sh update` di server tujuan agar versi aplikasi, aset, skema, dan semua layanan aktif bersama. Uji login, pesan lama, kirim pesan baru, serta koneksi WebSocket. [Referensi PostgreSQL untuk pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html).

## Panggilan suara, kamera dan layar

HTTPS dan Reverb menyediakan izin browser serta sinyal panggilan. Untuk suara WebRTC antarjaringan, siapkan STUN dan relay TURN yang dapat dijangkau peserta, lalu isi `STUN_URLS`, `TURN_URLS`, dan `TURN_AUTH_SECRET`. Untuk ruang media LiveKit, gunakan layanan LiveKit dengan URL `wss://` publik yang dapat dicapai browser dan server, `LIVEKIT_API_KEY`, dan `LIVEKIT_API_SECRET`. Pada self-hosted LiveKit pertahankan `room.auto_create: false` sesuai kebijakan pencabutan akses Jilcord. Lalu jalankan pembaruan dan uji panggilan dengan dua perangkat pada jaringan berbeda.

Domain aplikasi dan tunnel HTTP meneruskan sinyal web. Paket media mengikuti kandidat ICE dan port media yang dikonfigurasi pada TURN atau LiveKit. Pastikan firewall server media mengizinkan jalur tersebut. [Panduan media Jilcord](pengembangan.md#media-dengan-livekit) · [Port LiveKit dan firewall](https://docs.livekit.io/transport/self-hosting/ports-firewall/).
