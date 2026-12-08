# SaaS Go

Boilerplate REST API dengan Go, Gin, MySQL, dan contoh CRUD untuk task. Handler meneruskan request ke service. Service bergantung pada interface di `application/ports`, dan repository MySQL mengimplementasikan interface tersebut. Wiring aplikasi ada di `internal/bootstrap`.

## Jalankan secara lokal

Butuh Go 1.25 atau lebih baru, MySQL 8+, dan klien `mysql`. Jalankan perintah dari root proyek.

1. Buat database dan akun lokal lewat klien MySQL sebagai administrator. Sesuaikan kredensial jika memakai akun sendiri.

   ```sql
   CREATE DATABASE saas_go CHARACTER SET utf8mb4;
   CREATE USER 'saas_go'@'127.0.0.1' IDENTIFIED BY 'saas_go_local';
   GRANT SELECT, INSERT, UPDATE, DELETE ON saas_go.* TO 'saas_go'@'127.0.0.1';
   ```

2. Terapkan migrasi sebagai administrator MySQL. Jalankan file `down.sql` hanya jika ingin menghapus tabel beserta datanya.

   ```sh
   mysql -u root -p saas_go --execute="SOURCE migrations/000001_create_tasks.up.sql"
   ```

3. Sesuaikan `.env` dengan koneksi MySQL lokal. Jika file belum ada, salin `.env.example` ke `.env`. Environment variable sistem mengesampingkan nilai di file.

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

## Migrasi tabel users

Jalankan `go run ./cmd/migrate` dari root proyek. Perintah ini memakai konfigurasi
database dari `.env` dan environment. Akun MySQL yang menjalankan migrasi
memerlukan hak `CREATE` pada database tujuan.

## Endpoint

| Method | Path | Hasil sukses |
| --- | --- | --- |
| GET | `/health` | 200 jika koneksi MySQL tersedia |
| GET | `/api/v1/users?page=1&pageSize=20` | 200 dan daftar user beserta `created_at` dan `updated_at` |
| POST | `/api/v1/users/register` | 201 dan ringkasan user yang dibuat |
| POST | `/api/v1/tasks` | 201 dan header `Location` |
| GET | `/api/v1/tasks?limit=20&offset=0` | 200 dan daftar task, maksimum 100 per halaman |
| GET | `/api/v1/tasks/:id` | 200 dan detail task |
| PUT | `/api/v1/tasks/:id` | 200 dan data pengganti |
| DELETE | `/api/v1/tasks/:id` | 204 tanpa body |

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

Body JSON untuk POST dan PUT task:

```json
{"title":"Pelajari Go Gin","completed":false}
```

`title` wajib dan maksimal 200 karakter setelah spasi tepi dipangkas. `completed` default ke `false` saat tidak disertakan. PUT mengganti kedua nilai.

Respons JSON memakai format `status`, `message`, dan `data`. Endpoint daftar
mengembalikan array, misalnya `{"status":200,"message":"OK","data":[]}`.
Respons error menambahkan `errorCode`, misalnya
`{"status":404,"message":"task not found","data":null,"errorCode":"TASK_NOT_FOUND"}`.
Respons HTTP 204 dikirim tanpa body.

Contoh PowerShell:

```powershell
Invoke-RestMethod http://127.0.0.1:8080/health
Invoke-RestMethod http://127.0.0.1:8080/api/v1/tasks -Method Post -ContentType 'application/json' -Body '{"title":"Pelajari Go Gin","completed":false}'
Invoke-RestMethod http://127.0.0.1:8080/api/v1/tasks
```
