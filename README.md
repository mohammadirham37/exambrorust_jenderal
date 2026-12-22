# ExamBro Jenderal

Browser ujian yang mengunci perangkat siswa. Soal tetap berada di Google Form, Moodle, atau LMS yang sudah dipakai sekolah.

| Folder | Isi | Teknologi |
| --- | --- | --- |
| `web` | Portal proktor dan API | Go (chi), Svelte 5, shadcn-svelte, PostgreSQL |
| `desktop` | Aplikasi siswa Windows, macOS, Linux | Rust, Tauri 2 |
| `mobile` | Aplikasi siswa Android 8+ | Kotlin, Jetpack Compose |

## Alur

1. Proktor login dengan Google, mengisi Ruangan / Sekolah dan URL ujian, lalu klik **Generate Token**. Token 6 karakter berlaku 5 menit.
2. Siswa mengisi email Google proktor, token, dan nama di aplikasi.
3. Perangkat terkunci, lalu soal terbuka. Aplikasi melapor ke server setiap 15 detik, dan langsung saat ada pelanggaran.
4. Proktor memantau status dan pelanggaran di dashboard. Siswa dianggap offline setelah 60 detik tanpa laporan.
5. Siswa menekan **Selesai Ujian**, atau proktor menutup ujian. Kunci dilepas.

Generate ulang dengan URL yang sama melanjutkan ujian yang sama; token lama langsung mati. URL berbeda menutup ujian lama dan membuat ujian baru.

## Web

Butuh Go 1.27, Node 22, dan PostgreSQL (misalnya dari DBngin).

```sh
createdb -h 127.0.0.1 -U postgres exambro
createdb -h 127.0.0.1 -U postgres exambro_test   # hanya untuk tes; isinya dikosongkan setiap tes
cd web
cp backend/.env.example backend/.env
make dev-api      # terminal 1, http://localhost:8080
make dev-web      # terminal 2, http://localhost:5173
make test
```

Tabel dibuat otomatis saat server dijalankan.

**Produksi.** `make build` menghasilkan satu berkas `web/bin/exambro-server` berisi API dan portal. Jalankan di belakang nginx atau Caddy dengan HTTPS, dan atur environment berikut:

- `DATABASE_URL`, dan `BASE_URL` dengan alamat `https://` publik
- `GOOGLE_CLIENT_ID` dan `GOOGLE_CLIENT_SECRET`, dengan redirect URI `<BASE_URL>/auth/google/callback`
- `DEV_LOGIN=false` dan `TRUST_PROXY=true`
- `SUPERADMIN_EMAILS`: email yang boleh memantau semua proktor di `/admin`, pisahkan dengan koma

Tautan unduhan di halaman depan mengarah ke rilis GitHub terbaru. Setiap rilis harus memuat berkas dengan nama yang tercantum di `web/frontend/src/lib/downloads.ts`.

## Desktop

```sh
cd desktop
npm install
EXAMBRO_NO_LOCK=1 npm run dev                       # tanpa mengunci komputer Anda
EXAMBRO_SERVER=https://server-anda npm run build    # installer untuk OS yang sedang dipakai
```

`EXAMBRO_NO_LOCK` hanya berlaku di build debug. **Tanpa variabel itu, build debug pun mengunci layar serta menutup browser dan aplikasi chat yang sedang terbuka.**

Installer tiap OS harus dibuat di OS tersebut. Workflow GitHub Actions membuat ketiganya. Di Linux dibutuhkan `libwebkit2gtk-4.1-dev librsvg2-dev libssl-dev`.

## Mobile

Buka folder `mobile` di Android Studio, atau:

```sh
cd mobile
./gradlew :app:assembleDebug     # server bawaan: http://10.0.2.2:8080 (localhost komputer dari emulator)
./gradlew :app:assembleRelease   # butuh keystore.properties, lihat keystore.properties.example
```

## Batas penguncian

Tidak ada aplikasi biasa yang bisa mengunci perangkat sepenuhnya. Karena itu pelanggaran juga dicatat, dan pengawasan di ruangan tetap diperlukan.

| Platform | Yang tidak bisa dicegah |
| --- | --- |
| Windows | Ctrl+Alt+Del. Kembali dari sana dan membuka aplikasi lain akan tercatat. Jendela aplikasi lain di atas soal tercatat dan jendela ujian dinaikkan lagi. |
| macOS | Cmd+Tab diblokir sistem tetapi tidak tercatat. Perekam layar di macOS 15+ bisa mengabaikan perlindungan layar. Jendela aplikasi lain yang selalu di atas tidak terdeteksi. |
| Linux | Pintasan yang sudah dipegang GNOME/KDE. Pakai sesi Xorg; Wayland hanya mendeteksi sebagian. |
| Android | Siswa bisa melepas sematan. Soal langsung disembunyikan dan kejadiannya tercatat. Jendela melayang dan layar terpisah diperlakukan sama. |

Yang tidak bisa dideteksi di semua platform: perangkat kedua (HP lain, contekan kertas), aplikasi ExamBro yang dimodifikasi, dan siswa yang membuka link soal di browser biasa. Jangan bagikan link soal di luar portal, dan buka formulir hanya selama jam ujian.

Di Android 17+, aplikasi meminta izin jaringan lokal bila server atau halaman ujian berada di LAN sekolah. Siswa harus memilih **Izinkan**.

Google dapat menolak login akun di dalam aplikasi ("browser ini mungkin tidak aman"). Uji dulu, atau pakai formulir yang tidak mewajibkan login.

## Merilis versi baru

1. Naikkan versi di `desktop/src-tauri/tauri.conf.json`, `desktop/src-tauri/Cargo.toml` (dan `Cargo.lock`), serta `versionName` dan `versionCode` di `mobile/app/build.gradle.kts`.
2. Push ke `main` dan tunggu GitHub Actions selesai.
3. Jalankan `./rilis.sh <run-id> catatan.md`. Skrip ini butuh kunci lokal yang tidak ada di repo: `mobile/exambro-release.jks`, `mobile/keystore.properties`, `desktop/exambro-updater.key`, dan `desktop/exambro-updater.password`.

Aplikasi yang sudah terpasang membaca `latest.json` dari rilis terbaru dan menampilkan tombol Perbarui di layar masuk.
