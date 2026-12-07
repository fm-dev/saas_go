# Go Clean API

Boilerplate REST API dengan Go, Gin, MySQL, dan contoh CRUD untuk task. Handler meneruskan request ke service. Service bergantung pada interface di `application/ports`, dan repository MySQL mengimplementasikan interface tersebut. Wiring aplikasi ada di `internal/bootstrap`.

## Jalankan secara lokal

Butuh Go 1.25 atau lebih baru, MySQL 8+, dan klien `mysql`. Jalankan perintah dari folder `go-clean-api`.

1. Buat database dan akun lokal lewat klien MySQL sebagai administrator. Sesuaikan kredensial jika memakai akun sendiri.

   ```sql
   CREATE DATABASE go_clean_api CHARACTER SET utf8mb4;
   CREATE USER 'go_api'@'127.0.0.1' IDENTIFIED BY 'go_api_local';
   GRANT SELECT, INSERT, UPDATE, DELETE ON go_clean_api.* TO 'go_api'@'127.0.0.1';
   ```

2. Terapkan migrasi sebagai administrator MySQL. Jalankan file `down.sql` hanya jika ingin menghapus tabel beserta datanya.

   ```sh
   mysql -u root -p go_clean_api --execute="SOURCE migrations/000001_create_tasks.up.sql"
   ```

3. Sesuaikan `.env` dengan koneksi MySQL lokal. Jika file belum ada, salin `.env.example` ke `.env`. Environment variable sistem mengesampingkan nilai di file.

   ```sh
   go run ./cmd/api
   ```

API tersedia di `http://127.0.0.1:8080`.

## Endpoint

| Method | Path | Hasil sukses |
| --- | --- | --- |
| GET | `/health` | 200 jika koneksi MySQL tersedia |
| POST | `/api/v1/tasks` | 201 dan header `Location` |
| GET | `/api/v1/tasks?limit=20&offset=0` | 200 dan daftar task, maksimum 100 per halaman |
| GET | `/api/v1/tasks/:id` | 200 dan detail task |
| PUT | `/api/v1/tasks/:id` | 200 dan data pengganti |
| DELETE | `/api/v1/tasks/:id` | 204 tanpa body |

Body JSON untuk POST dan PUT:

```json
{"title":"Pelajari Go Gin","completed":false}
```

`title` wajib dan maksimal 200 karakter setelah spasi tepi dipangkas. `completed` default ke `false` saat tidak disertakan. PUT mengganti kedua nilai.

Respons JSON sukses memakai kunci `data`, misalnya `{"data":{"id":1,"title":"Pelajari Go Gin","completed":false}}`. Respons error memakai bentuk `{"error":{"message":"task not found"}}`.

Contoh PowerShell:

```powershell
Invoke-RestMethod http://127.0.0.1:8080/health
Invoke-RestMethod http://127.0.0.1:8080/api/v1/tasks -Method Post -ContentType 'application/json' -Body '{"title":"Pelajari Go Gin","completed":false}'
Invoke-RestMethod http://127.0.0.1:8080/api/v1/tasks
```
