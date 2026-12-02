# Daftar tiket

Kerjakan seperti di kantor: buat tiap tiket sebagai **Issue** di GitHub/Gitea, kerjakan di branch `tck-XXX-nama-singkat`, lalu buka **Pull Request** yang menyebut nomor issue-nya (`Closes #12`). Setiap PR wajib menyertakan test kalau mengubah logika.

Tiket bertanda ⭐ adalah prioritas kalau waktunya hanya 12–24 jam sebelum wawancara.

---

## Bulan 1: setup dan bug kecil

- [ ] ⭐ **TCK-101 Jalankan service secara lokal.** Ikuti README sampai `GET /healthz` mengembalikan `ok`. Kalau ada langkah yang kurang atau salah, perbaiki README-nya.
- [ ] **TCK-102 Standar kode.** Tambahkan `.golangci.yml` (golangci-lint v2) dan jalankan di CI. Perbaiki semua warning yang muncul.
- [ ] **TCK-103 Bug: reporter tidak dicek.** `POST /tickets` dengan `reporter_id` yang tidak ada tetap berhasil. Seharusnya ditolak dengan 422. Buat `UserRepository.Exists` dan test-nya.

## Bulan 2: task kecil, kode dan dokumen

- [ ] **TCK-201 Validasi config.** `APP_ENV` hanya boleh `dev`, `staging` atau `production`, dan `PORT` harus angka. Aplikasi harus berhenti dengan pesan jelas kalau config salah. Tambahkan test untuk `config.Load`.
- [ ] **TCK-202 Dokumen repositori.** Buat `CONTRIBUTING.md` (aturan nama branch, format commit, cara review) dan `.github/pull_request_template.md`.
- [ ] **TCK-203 Refactor: helper parse ID.** Pindahkan parsing `:id` ke satu fungsi yang dipakai semua handler.

## Bulan 3: task sedang, error handling, lapisan kode, unit test

- [ ] ⭐ **TCK-301 Error validasi per field.** Ganti pesan mentah dari validator menjadi:
  `{"error":{"code":"validation_error","message":"...","fields":{"title":"min 5 characters"}}}`
- [ ] **TCK-302 Recovery dalam format JSON.** Ganti `gin.Recovery()` dengan middleware yang mencatat panic beserta stack trace dan `request_id` ke log, lalu mengembalikan error 500 dalam format standar.
- [ ] **TCK-303 Jangan bocorkan error database.** Ubah unique violation menjadi 409, error lain menjadi 500 generik. Tambahkan test yang memastikan pesan error dari Postgres tidak pernah sampai ke client.
- [ ] **TCK-304 Test handler create.** Test dengan `httptest` untuk body valid, body bukan JSON, dan field yang kurang.

## Bulan 4: task menengah, logika bisnis, pagination, validasi

- [ ] ⭐ **TCK-401 List tiket dengan pagination.** Endpoint `GET /tickets?page=1&per_page=20&status=open&priority=high`. Nilai `per_page` maksimal 100. Response menyertakan `meta: {page, per_page, total}`.
- [ ] ⭐ **TCK-402 Alur status.** Transisi yang boleh: `open → in_progress → resolved → closed` dan `resolved → in_progress` (reopen). Transisi lain ditolak dengan 422. Tulis table-driven test untuk semua kombinasi.
- [ ] **TCK-403 Assign tiket.** Hanya user dengan role `agent` yang boleh menjadi assignee. Assign otomatis mengubah status `open` menjadi `in_progress`.

## Bulan 5: dokumentasi dan keamanan

- [ ] ⭐ **TCK-501 Register dan login.** Password di-hash dengan bcrypt. Login mengembalikan JWT HS256. Tambahkan `JWT_SECRET` (minimal 32 karakter, wajib ada) dan `ACCESS_TOKEN_TTL` ke config.
- [ ] ⭐ **TCK-502 Middleware auth.** Semua `/tickets` wajib memakai token. `reporter_id` diambil dari klaim token, bukan dari body (hapus TODO di `service/ticket_service.go`).
- [ ] ⭐ **TCK-503 Hak akses (cegah IDOR).** Reporter hanya bisa melihat tiketnya sendiri. Agent bisa melihat tiket yang di-assign kepadanya. Admin bisa melihat semua. Hanya admin yang boleh `DELETE`. Tambahkan test untuk setiap role.
- [ ] **TCK-504 Perlindungan data sensitif.** Rate limit untuk `/auth/login`, email dimasking di log (`s***@mail.com`), dan test yang memastikan `password_hash` tidak pernah muncul di response.
- [ ] ⭐ **TCK-505 Dokumentasi OpenAPI.** Jalankan `swag init`, sajikan Swagger UI di `/docs`, dan beri anotasi pada semua endpoint termasuk skema error-nya.

## Bulan 6: task besar, rilis, serah terima

- [ ] **TCK-601 Migrasi database berversi.** Ganti `AutoMigrate` dengan `golang-migrate` (`migrations/0001_init.up.sql` / `.down.sql`) dan tambahkan tabel `comments`.
- [ ] **TCK-602 Komentar tiket.** Endpoint `POST` dan `GET /tickets/{id}/comments` dengan aturan akses yang sama seperti TCK-503.
- [ ] ⭐ **TCK-603 Alur rilis.** CI membangun image. Merge ke `main` di-deploy ke staging, tag `v*` di-deploy ke production. Perbarui `CHANGELOG.md` dan buat tag `v1.0.0`.
- [ ] **TCK-604 Serah terima.** Tulis `HANDOVER.md` berisi cara menjalankan, daftar env var, alur deploy, known issues, dan saran ke depan. Siapkan presentasi 10 menit.
