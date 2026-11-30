# StockMate Backend

Backend Golang untuk aplikasi StockMate (inventory toko multi-tenant).

## Stack

- Golang 1.22, Gin, GORM, Postgres (fallback SQLite untuk dev), JWT, Midtrans Snap API.

## Cara Run

1. Install Go 1.22+.
2. Copy env:

```bash
cp .env.example .env
```

Isi `JWT_SECRET` dan Midtrans keys. `DATABASE_URL` kosongkan untuk pakai SQLite (`stockmate.db`), atau isi URL Postgres:

```
DATABASE_URL=postgres://user:pass@localhost:5432/stockmate?sslmode=disable
```

3. Install deps dan run:

```bash
cd backend
go mod tidy
go run .
```

Server jalan di `http://localhost:8080` (atau sesuai `PORT`).

4. Buat superadmin (sekali saja, via register lalu update role manual di DB, atau via SQL):

```sql
UPDATE users SET role='admin_app' WHERE email='admin@stockmate.id';
```

Admin tidak terikat tenant (`tenant_id` NULL).

## Ringkasan API

Public:

- `POST /api/register` : daftar tenant + owner. Body: `{ nama_toko, alamat, telepon, name, email, password }`
- `POST /api/login` : Body: `{ email, password }` -> `{ token, user }`
- `POST /api/midtrans/notification` : webhook Midtrans.

Protected (header `Authorization: Bearer <token>`):

- `GET /api/me`
- Products: `GET/POST /api/products`, `GET/PUT/DELETE /api/products/:id`, `GET /api/products/low-stock`, `GET /api/products/barcode/:barcode`
- Stock: `POST /api/stock/masuk`, `POST /api/stock/keluar`, `GET /api/stock/movements?product_id=`
- Suppliers: `GET/POST /api/suppliers`, `GET/PUT/DELETE /api/suppliers/:id`, `POST /api/suppliers/:id/purchases`, `GET /api/suppliers/:id/purchases`, `GET /api/purchases`
- Transactions: `POST /api/transactions`, `GET /api/transactions`, `GET /api/transactions/:id`
- Reports: `GET /api/reports/summary`, `GET /api/reports/low-stock`, `GET /api/reports/top-products`
- Subscriptions: `POST /api/subscriptions`, `GET /api/subscriptions`, `GET /api/subscriptions/active`
- Feedback (tenant): `POST /api/feedback`, `GET /api/feedback`

Admin (`role=admin_app`):

- `GET /api/admin/tenants`
- `GET /api/admin/stats`
- `GET /api/admin/feedback`
- `PUT /api/admin/feedback/:id`
- `GET /api/admin/subscriptions`

## Subscription

- Harga default Rp25.000/bulan (`SUBSCRIPTION_PRICE`).
- `POST /api/subscriptions` membuat order Midtrans dan mengembalikan `snap_token` + `redirect_url` untuk dibayar di frontend.
- Webhook `POST /api/midtrans/notification` memverifikasi signature SHA512 dan mengaktifkan tenant 30 hari jika `capture/settlement`.
