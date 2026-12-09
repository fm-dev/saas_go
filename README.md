# SaaS Go

API GraphQL untuk user, role, parent menu, dan submenu dengan Go, Gin, GORM, dan MySQL. Resolver meneruskan request ke service query dan mutation. Service bergantung pada interface di `application/ports`, dan repository MySQL mengimplementasikan interface tersebut. Wiring aplikasi ada di `internal/bootstrap`.

## Jalankan secara lokal

Butuh Go 1.25 atau lebih baru, MySQL 8+, dan klien `mysql`. Jalankan perintah dari root proyek.

1. Buat database dan akun lokal lewat klien MySQL sebagai administrator. Sesuaikan kredensial jika memakai akun sendiri.

   ```sql
   CREATE DATABASE saas_go CHARACTER SET utf8mb4;
   CREATE USER 'saas_go'@'127.0.0.1' IDENTIFIED BY 'saas_go_local';
   GRANT SELECT, INSERT, UPDATE, DELETE ON saas_go.* TO 'saas_go'@'127.0.0.1';
   ```

2. Sesuaikan `.env` dengan koneksi MySQL lokal. Jika file belum ada, salin `.env.example` ke `.env`. Environment variable sistem mengesampingkan nilai di file.

3. Untuk database baru, jalankan migrasi tabel dengan `go run ./cmd/migrate` dengan akun yang memiliki hak `CREATE`. Setelah tabel tersedia, jalankan API.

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

## GraphQL

Kirim request ke `POST /graphql` dengan `Content-Type: application/json`.
Endpoint `GET /health` memeriksa koneksi MySQL untuk probe layanan.

| Query | Hasil |
| --- | --- |
| `users(page: Int!, pageSize: Int!, status: Boolean, filter: String)` | Daftar user dengan pagination |
| `user(id: ID!)` | Detail user dan kode role |
| `userMenus(userId: ID!)` | Parent menu dan submenu aktif berdasarkan role user |
| `parentMenus` | Daftar parent menu aktif dan nonaktif |
| `subMenus(parentMenuId: ID!)` | Daftar submenu aktif dan nonaktif untuk parent yang dipilih |

| Mutation | Fungsi |
| --- | --- |
| `registerUser(input: RegisterUserInput!)` | Registrasi user |
| `updateUserRole(userId: ID!, roleCode: String!)` | Tetapkan role aktif untuk user berdasarkan kode role |
| `createParentMenu(input: CreateMenuInput!)` | Buat parent menu |
| `createSubMenu(parentMenuId: ID!, input: CreateSubMenuInput!)` | Buat submenu |
| `createRole(input: CreateRoleInput!)` | Buat role |
| `grantParentMenu(roleId: ID!, parentMenuId: ID!)` | Beri role akses ke parent menu |

Gunakan ID desimal sebagai string. `users` menerima `page` mulai dari 1 dan
`pageSize` antara 1 dan 100. `status` memfilter akun aktif atau nonaktif dan
`filter` mencocokkan potongan teks pada username atau email. `total`
berisi jumlah sebelum pagination dan dikirim sebagai string desimal.

Contoh body JSON untuk menu user

```json
{
  "query": "query UserMenus($userId: ID!) { userMenus(userId: $userId) { id menuCode menuName subMenus { id menuName path } } }",
  "variables": { "userId": "7" }
}
```

Contoh melihat detail user dan mengganti role berdasarkan kode

```graphql
query UserDetail {
  user(id: "7") { id username fullName roleCode }
}

mutation ChangeRole {
  updateUserRole(userId: "7", roleCode: "manager") { id username roleCode }
}
```

Untuk `updateUserRole`, set `USER_ROLE_ADMIN_TOKEN` di environment server
dan kirim header `Authorization: Bearer <token>` dari klien administratif.
Simpan token di server atau klien administratif dan hindari menaruhnya dalam
kode frontend. Mutation mengembalikan `FORBIDDEN` jika token belum diatur
atau tidak cocok. Role yang dipilih harus sudah ada dan aktif.

Contoh mutation untuk dijalankan satu per satu. Gunakan ID dari respons
pembuatan parent menu dan role untuk operasi berikutnya.

```graphql
mutation RegisterUser {
  registerUser(input: {
    username: "budi", fullName: "Budi Santoso",
    email: "budi@example.com", password: "contoh-password"
  }) { id username fullName }
}

mutation CreateParent {
  createParentMenu(input: {menuCode: "settings", menuName: "Pengaturan"}) {
    id menuName
  }
}

mutation CreateSub {
  createSubMenu(parentMenuId: "7", input: {
    menuCode: "profiles", menuName: "Profil", path: "/settings/profiles"
  }) { id parentMenuId path }
}

mutation CreateRole {
  createRole(input: {roleCode: "manager", roleName: "Manager"}) {
    id roleCode
  }
}

mutation GrantMenu {
  grantParentMenu(roleId: "2", parentMenuId: "7") {
    id roleId parentMenuId
  }
}
```

Jika mengirim beberapa operasi bernama dalam satu dokumen, isi
`operationName` untuk memilih operasi yang dijalankan. Field menu
`sortOrder` dan `isActive` default ke `0` dan `true`. Role baru juga
aktif secara default.

Hasil GraphQL berada di `data`. Jika operasi gagal, periksa `errors`
dan `errors[].extensions.code`, meskipun respons HTTP berstatus 200.
Definisi input dan output ada di
[`schema.graphql`](internal/api/graphqlapi/schema.graphql).

Untuk server database yang mewajibkan TLS, gunakan `DB_TLS=true`.
