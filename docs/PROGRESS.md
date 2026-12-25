# Progres Jilcord

## Pemulihan sesi · 24 Desember 2026

Baseline Git `fd41b0f` pada `main`. Saat sesi dimulai, perubahan lokal mencakup aturan ignore Playwright, enam skill, konfigurasi Playwright, lockfile skill, dan folder `referesi-ui/`. Tidak ditemukan dokumen roadmap terpisah. README menjelaskan fitur produk. [Panduan pengembangan](pengembangan.md) mencatat konfigurasi dan prosedur tes.

**Sudah diimplementasikan** — autentikasi, komunitas dan kanal, pesan real-time, balasan, reaksi, sematan, pertemanan, DM, grup privat, blokir, notifikasi dan status baca. Riwayat Git juga mencatat panggilan pribadi WebRTC, ruang suara kanal hingga empat anggota, dan integrasi ruang media LiveKit.

**Keputusan arsitektur** — modular monolith Laravel Go. Data dan otorisasi berada di server. Inertia menyajikan halaman React. Reverb memberi sinyal perubahan, sedangkan permintaan HTTP mengambil data privat. LiveKit bersifat opsional.

**Milestone UI** — prioritas pertama adalah ruang chat komunitas. Referensi lokal meliputi rediscord, Discord-UI-Clone, desain Stitch, dan dua tangkapan layar. Pertahankan identitas Jilcord, alur chat, serta kontrak Inertia dan rute yang ada.

## Lingkungan Codex saat pemulihan

- Skill repo Laravel Go: writing-laravel-go-apps, database-and-models, validation-and-input, auth-and-authorization, queues-and-workflows, ai-sdk, testing-laravel-go-apps, inertia-frontend, upgrading-laravel-go.
- Skill repo lainnya: andrej-karpathy-skill, caveman, frontend-design, playwright-cli, vercel-react-best-practices, web-design-guidelines.
- Katalog sesi juga menyediakan imagegen, openai-docs, skill-creator, skill-installer, karpathy-guidelines dan Caveman tingkat pengguna.
- Plugin dengan skill yang ditampilkan dalam sesi: Sound, Pages, Sites, Video Tool, Visualize, Work Pets dan Plugin Management. Katalog sesi dapat berbeda pada sesi berikutnya.
- Skill dan plugin bernama Codex Security tidak ditemukan pada sesi ini. Review defensif manual dan tes proyek dicatat berdasarkan lingkup aktual.

### Verifikasi baseline

- `go vet ./...`, `go test -count=1 ./...` dan `go test -race -count=1 ./...` lulus. Suite fitur memuat pengujian isolasi komunitas/DM, otorisasi langganan, CSRF, validasi, moderasi dan kapasitas ruang.
- Halaman Workspace menerima maksimal 200 anggota. Kehadiran daring berasal dari langganan presence Reverb. Desain harus membedakan anggota yang ditampilkan, jumlah keseluruhan, dan kehadiran.
- Integrasi TURN lintas jaringan, PostgreSQL paralel, dan media LiveKit memerlukan verifikasi terpisah dari suite Go lokal.

## Milestone UI ruang chat · 24 Desember 2026

**Selesai.** Pada desktop, rail komunitas menyediakan akses langsung ke komunitas, pembuatan, dan undangan. Sidebar kanal memakai ilustrasi danau Jilcord yang sudah tersedia. Topik kanal, daftar anggota, aksi pesan dan kolom tulis memiliki ruang tersendiri. Pada ponsel, menu kanal memberi ruang lebih banyak untuk percakapan. Pengguna baru mendapat pilihan buat atau gabung komunitas dari halaman awal.

**Implementasi.** Halaman Workspace dan komponen Conversation, Dialog, serta UserDock memakai props dan rute lama. Fokus keyboard kembali ke pemicu setelah dialog ditutup. Tailwind memindai sumber aplikasi di resources/js dan resources/views. Formatter dan linter melewati sumber referensi, dan formatter melewati metadata alat lokal. CSS produksi pada checkout ini turun dari 69.111 menjadi 41.544 byte.

**Pengujian.** TypeScript, lint/format dan build produksi lulus. Tester menjalankan suite chat Playwright pada SQLite sementara dan Reverb lokal. Ketiga skenario lulus sebelum dan sesudah perubahan. Composer dapat dijangkau tanpa overflow horizontal pada lebar 320, 390, 768, 1024 dan 1440 px. Alur buat dan pindah komunitas, pencarian dan pemilihan kanal di ponsel, daftar anggota, serta pemulihan fokus diuji.

**Bug dan keamanan.** Escape pada dialog sempat menghilangkan fokus pemicu. Perbaikan diverifikasi pada rail dan dialog anggota ponsel. Saat berpindah komunitas dengan cepat, Pusher dapat mencatat socket sedang menutup. Tester mengamati pesan yang sama pada baseline. Tes sinkronisasi dan pencabutan akses lulus. Tidak ada perubahan endpoint, otorisasi atau skema.

**Berikutnya.** Telusuri siklus langganan Reverb saat komunitas berganti cepat. Halaman Teman dan pesan serta pengaturan akun masih memakai desain sebelumnya. Pengujian perangkat fisik dan integrasi media lintas jaringan masih terbuka.

**Regresi tersimpan.** `tests/e2e/workspace.spec.ts` menguji fokus setelah Escape, perpindahan komunitas, menu ponsel, tautan langsung ke percakapan dan persistensi draf. Pada revisi akhir, suite chat lulus 3/3 dan tes workspace lulus 1/1. Jalankan keduanya sesuai instruksi database sementara di panduan pengembangan. Review defensif pada diff UI tidak menemukan masalah tingkat tinggi atau kritis. Build berhasil dengan peringatan ukuran chunk LiveKit.

## Pencarian pesan kanal · 24 Desember 2026

Milestone UI sebelumnya tersedia di origin/main pada commit `2923c41`. Pengembangan berikutnya menambahkan pencarian riwayat dari kanal aktif. Hasil menggunakan data server sehingga pesan lama dapat ditemukan meski belum dimuat di layar. Akses mengikuti keanggotaan komunitas.

**Implementasi.** Tombol **Cari pesan** di header kanal menerima 2–120 karakter. Hasil menampilkan pengirim, waktu, dan isi dari maksimal 30 pesan terbaru yang cocok. Pengguna dapat mencari tanpa kehilangan draf. Endpoint `GET /channels/{channel}/messages/search?q=...` memeriksa keanggotaan, mengecualikan pesan terhapus, dan membatasi permintaan hingga 30 per menit. Kueri terparameterisasi mencocokkan karakter persen dan garis bawah secara literal. Instalasi tidak memerlukan migrasi.

**Verifikasi.** Tes fitur mencakup pengunjung, nonanggota, pencabutan akses, batas panjang masukan, isolasi kanal, isi setelah edit/hapus, urutan dan batas hasil. Tes Playwright workspace pada SQLite sementara lulus untuk pencarian di ponsel, hasil kosong, pemulihan fokus, dan draf. Review defensif perubahan tidak menemukan masalah tingkat tinggi atau kritis. TypeScript, lint dan build produksi lulus. Performa pencarian pada volume produksi belum diukur.

## Deployment VPS · 25 Desember 2026

**Tersedia.** `bash deploy.sh domain HOST` memasang stack dengan Caddy. `bash deploy.sh tunnel HOST` memakai named Cloudflare Tunnel. Keduanya membangun aset dan binary, menyiapkan PostgreSQL 17, menjalankan migrasi produksi, worker antrean, dan Reverb. Mode `init` menyiapkan konfigurasi privat terlebih dahulu. Update membangun revisi lokal dan mencadangkan database yang sudah ada sebelum migrasi. Status, log, backup dan panduan pemulihan tersedia di [panduan VPS](deploy.md).

**Arsitektur.** Satu host dan satu jalur masuk aktif. PostgreSQL dan Reverb menggunakan jaringan Docker privat. Aplikasi menerima header penerusan dari alamat proxy yang dikonfigurasi. Volume menyimpan data antar-pembaruan. Rahasia dihasilkan sekali dalam `deploy/.env`. Kunci publik Reverb disertakan saat build frontend. Email produksi, relay TURN, serta media LiveKit memerlukan konfigurasi penyedia masing-masing.

**Verifikasi.** Go test, vet, lint dan tes origin melalui proxy lulus. QA membangun image produksi dan menguji instalasi domain pada loopback dengan CA lokal, migrasi, halaman login, health check, handshake WebSocket 101, update serta pemulihan dump PostgreSQL ke database kosong dengan 12 migrasi. Profil tunnel lolos validasi Compose dan pemeriksaan perintah readiness connector. Sertifikat ACME publik dan tunnel aktif ke domain pengguna membutuhkan DNS serta token nyata dan belum diuji.
