# SaaS Go

REST API untuk registrasi dan daftar user dengan Go, Gin, GORM, dan MySQL. Handler meneruskan request ke service query dan mutation. Service bergantung pada interface di `application/ports`, dan repository MySQL mengimplementasikan interface tersebut. Wiring aplikasi ada di `internal/bootstrap`.

## Jalankan secara lokal

Butuh Go 1.25 atau lebih baru, MySQL 8+, dan klien `mysql`. Jalankan perintah dari root proyek.

1. Buat database dan akun lokal lewat klien MySQL sebagai administrator. Sesuaikan kredensial jika memakai akun sendiri.

   ```sql
   CREATE DATABASE saas_go CHARACTER SET utf8mb4;
   CREATE USER 'saas_go'@'127.0.0.1' IDENTIFIED BY 'saas_go_local';
   GRANT SELECT, INSERT, UPDATE, DELETE ON saas_go.* TO 'saas_go'@'127.0.0.1';
   ```

2. Sesuaikan `.env` dengan koneksi MySQL lokal. Jika file belum ada, salin `.env.example` ke `.env`. Environment variable sistem mengesampingkan nilai di file.

3. Untuk database baru, jalankan migrasi tabel `users` dengan akun yang memiliki hak `CREATE`. Setelah tabel tersedia, jalankan API.

   ```sh
   go run ./cmd/api
   ```

API tersedia di `http://127.0.0.1:8080`.

## Access log

Atur `LOG_SUCCESS_PATH` dan `LOG_ERROR_PATH` di `.env` untuk menentukan tujuan
log JSON per baris. Status HTTP 4xx dan 5xx masuk ke `Log_error.log`, sementara
respons lainnya masuk ke `Log_success.log`. Placeholder `{Year-Month}` dan
`{Day}` mengikuti tanggal UTC. Jika path kosong, aplikasi memakai default Linux
atau Windows yang dicontohkan di `.env.example`.

## Migrasi tabel

Jalankan `go run ./cmd/migrate` dari root proyek. Perintah ini memakai konfigurasi
database dari `.env` dan environment. Akun MySQL yang menjalankan migrasi
memerlukan hak `CREATE` pada database tujuan. Perintah ini membuat tabel
`users`, `parent_menus`, `role_parent_menus`, `roles`, dan `sub_menus` yang
belum ada.

## Endpoint

| Method | Path | Hasil sukses |
| --- | --- | --- |
| GET | `/health` | 200 jika koneksi MySQL tersedia |
| GET | `/api/v1/users?page=1&pageSize=20` | 200 dan daftar user beserta `created_at` dan `updated_at` |
| GET | `/api/v1/users/{userID}/menus` | 200 dan menu aktif untuk role user, beserta `sub_menus` |
| POST | `/api/v1/users/register` | 201 dan ringkasan user yang dibuat |
| POST | `/api/v1/parent-menus` | 201 dan parent menu yang dibuat |
| GET | `/api/v1/parent-menus` | 200 dan daftar parent menu aktif maupun nonaktif |
| POST | `/api/v1/parent-menus/{parentID}/sub-menus` | 201 dan submenu yang dibuat |
| GET | `/api/v1/parent-menus/{parentID}/sub-menus` | 200 dan daftar submenu untuk parent tersebut |
| POST | `/api/v1/roles` | 201 dan role yang dibuat |
| POST | `/api/v1/role-parent-menus` | 201 dan akses parent menu yang diberikan ke role |

Contoh body pembuatan role

```json
{"role_code":"manager","role_name":"Manager","description":"Akses menu manajemen"}
```

Contoh body pemberian akses parent menu. Gunakan ID role dan parent menu yang sudah ada.

```json
{"role_id":2,"parent_menu_id":7}
```

Role atau parent menu yang tidak ditemukan menghasilkan 404. Kode role atau pasangan
role dan parent menu yang sudah ada menghasilkan 409.

Contoh body parent menu

```json
{"menu_code":"settings","menu_name":"Pengaturan","icon":"gear","sort_order":1}
```

Gunakan ID parent dari respons untuk membuat submenu. Contoh body submenu

```json
{"menu_code":"profiles","menu_name":"Profil","path":"/settings/profiles"}
```

`icon`, `sort_order`, dan `is_active` bersifat opsional. Nilai default
`sort_order` adalah `0` dan `is_active` adalah `true`. Kode menu duplikat
menghasilkan 409. Parent yang tidak ditemukan menghasilkan 404.

Untuk server database yang mewajibkan TLS, gunakan `DB_TLS=true`.

Daftar user mewajibkan `page` mulai dari 1 dan `pageSize` antara 1 dan 100.
`status=true` memilih akun aktif dan `status=false` memilih akun nonaktif.
`filter` mencari potongan teks pada username atau email. `updated_at` bernilai
`null` jika user belum pernah diperbarui.
Respons daftar user menyertakan `page`, `pageSize`, dan `total` di tingkat yang
sama dengan `data`. `total` menghitung semua user yang cocok dengan filter
sebelum pagination.

Body JSON untuk registrasi:

```json
{"username":"budi","full_name":"Budi Santoso","email":"budi@example.com","password":"contoh-password"}
```

Username dan email harus unik. Password minimal 8 karakter dan maksimal 72 byte.
Registrasi mengembalikan 409 jika username atau email sudah terdaftar.

Respons JSON memakai format `status`, `message`, dan `data`. Endpoint daftar
mengembalikan array, misalnya `{"status":200,"message":"OK","data":[]}`.
Respons error menambahkan `errorCode`, misalnya
`{"status":409,"message":"username or email already registered","data":null,"errorCode":"SAAS-USR-409"}`.

Contoh PowerShell:

```powershell
Invoke-RestMethod http://127.0.0.1:8080/health
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/users?page=1&pageSize=20'
```
