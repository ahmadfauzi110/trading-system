# Mini Realtime Trading System (Golang)

Backend mini exchange berbasiskan Golang dengan REST API, WebSocket realtime, engine matching sederhana, dan simulasi harga internal.

## Cara Menjalankan

1. Pastikan Go terinstal (versi 1.20+).
2. Dari root project:

```bash
go mod tidy
go run ./cmd/server
```

Server akan berjalan di `http://localhost:8080`.

### Menggunakan .env

Buat file `.env` di root project jika kamu ingin menyimpan konfigurasi environment secara lokal. File ini akan dibaca otomatis saat server dijalankan.

Contoh `.env`:

```env
JWT_SECRET=secret
REDIS_ADDR=localhost:6379
NATS_URL=nats://localhost:4222
```

Jika `.env` tidak ada, server akan tetap menggunakan environment variabel sistem.

## Arsitektur Singkat

- `cmd/server/main.go`: entrypoint aplikasi.
- `internal/api`: HTTP REST API.
- `internal/ws`: WebSocket hub dan client.
- `internal/store`: in-memory storage dan matching engine.
- `internal/domain`: tipe data domain (order, trade, ticker).
- `internal/realtime`: simulasi harga dan update ticker.

## Flow Sistem

1. Client submit order melalui REST `POST /orders`.
2. Engine matching dijalankan secara atomic dengan lock untuk mencegah race.
3. Order yang match menghasilkan trade dan memperbarui order status.
4. Market snapshot tersedia lewat REST `GET /market/snapshot`.
5. WebSocket `GET /ws` menerima langganan event realtime.
6. Simulasi harga internal meng-update ticker setiap beberapa detik.

## Trade Processing Flow

1. `POST /orders` menerima order baru dengan validasi JWT.
2. Handler membuat objek `domain.Order` dan meneruskan ke `usecase.CreateOrder`.
3. `usecase` memanggil `store.MatchOrder(order)` untuk menemukan order lawan terbuka.
4. `store.MatchOrder` mengurutkan order lawan, mencocokkan harga, dan membuat `domain.Trade`.
5. Setiap trade yang dibuat disimpan ke daftar `trades` dan order lawan di-update (`filled` / `status`).
6. Order baru juga di-update dan disimpan jika masih tersisa atau selesai.
7. Setelah trade selesai, sistem memperbarui ticker dan menyiarkan event ke WebSocket serta broker.
8. Response `POST /orders` mengembalikan order dan daftar trade yang terjadi.

## Asumsi

- 1000 order per menit (≈ 17 order/detik).
- 500 klien WebSocket aktif, masing-masing subscribe ke 1-5 stock.
- Broadcast tidak boleh blocking meskipun ada client lambat.
- Data disimpan in-memory.

## Potensi Race Condition dan Konsistensi

- Semua operasi mutasi order, trade, dan ticker dilakukan di dalam lock `sync.RWMutex`.
- Matching engine dan penambahan order dieksekusi dengan proteksi lock tunggal untuk menjaga konsistensi book.
- Karena order dapat masuk bersamaan, lock memastikan hanya satu perubahan state yang berjalan sekaligus.

## Strategi Broadcast Non Blocking

- Setiap WebSocket klien memiliki buffer channel `send`.
- Broadcast ke klien dilakukan non-blocking: jika buffer penuh, pesan tersebut dibuang untuk menjaga throughput.
- Ini mencegah satu klien lambat menghentikan distribusi update ke klien lain.

## Bottleneck Utama dan Cara Mengatasinya

1. Lock pada matching engine.
   - Optimasi: gunakan partitioning saham / shard orderbook bila beban meningkat.
2. Broadcast ke banyak klien.
   - Optimasi: channel terpisah dan non-blocking, shard subscriber per channel-stock.
3. Pembuatan snapshot orderbook.
   - Optimasi: hitung orderbook terbatas (top N) dan cache snapshot bila perlu.

## API Endpoint

- `POST /auth/token`
  - Body: `{ "user_id": "user-1" }` atau `{ "username": "alice" }`
  - Response: `{ "token": "..." }`
- `POST /orders`
  - Header: `Authorization: Bearer <token>`
  - Body: `{ "stock": "AAPL", "side": "BUY", "price": 135.5, "quantity": 10 }`
  - Contoh buy order: `side` harus `BUY`, misalnya membeli 10 lot AAPL pada harga 135.5.
  - Contoh sell order: `side` harus `SELL`, misalnya menjual 10 lot AAPL pada harga 135.5.
- `GET /orders?stock=AAPL&status=OPEN`
- `GET /trades?stock=AAPL&limit=20`
  - Menampilkan trade yang sudah dieksekusi.
- `GET /market/snapshot?stock=AAPL`
- `GET /metrics`

## Additional Features

- JWT authentication untuk endpoint order dan WebSocket.
- Rate limiting per IP untuk semua request.
- Optional Redis pub/sub untuk broadcast realtime event.
- Optional NATS publisher sebagai message broker.
- Request logging dan Prometheus monitoring.

## Environment Variables

- `JWT_SECRET`: secret untuk JWT token (default `secret`).
- `REDIS_ADDR`: alamat Redis untuk pub/sub, misalnya `localhost:6379`.
- `NATS_URL`: alamat NATS server, misalnya `nats://localhost:4222`.

> Kamu bisa menyimpan variabel ini di file `.env` di root project.

## WebSocket Documentation

### Connect

- Endpoint: `ws://localhost:8080/ws`

### Subscribe

Kirim JSON:

```json
{ "action": "subscribe", "channel": "market.ticker", "stock": "AAPL" }
```

Untuk subscribe ke update order, gunakan:

```json
{ "action": "subscribe", "channel": "market.order", "stock": "AAPL" }
```

Untuk subscribe ke update trade, gunakan:

```json
{ "action": "subscribe", "channel": "market.trade", "stock": "AAPL" }
```

### Unsubscribe

```json
{ "action": "unsubscribe", "channel": "market.trade", "stock": "AAPL" }
```

### Format Event

`market.order` event payload:

```json
{
  "type": "event",
  "channel": "market.order",
  "stock": "AAPL",
  "payload": {
    "id": "ORD-1",
    "stock": "AAPL",
    "side": "BUY",
    "price": 135.5,
    "quantity": 10,
    "filled": 0,
    "status": "OPEN",
    "created_at": "2026-06-05T11:00:00Z"
  }
}
```

`market.trade` event payload:

```json
{
  "type": "event",
  "channel": "market.trade",
  "stock": "AAPL",
  "payload": {
    "id": "trade-123",
    "stock": "AAPL",
    "price": 135.5,
    "quantity": 10,
    "buy_order_id": "order-1",
    "sell_order_id": "order-2",
    "created_at": "2026-06-05T11:00:00Z"
  }
}
```

`market.ticker` event payload:

```json
{
  "type": "event",
  "channel": "market.ticker",
  "stock": "AAPL",
  "payload": {
    "stock": "AAPL",
    "price": 135.5,
    "change": 0.25,
    "volume": 1000,
    "updated_at": "2026-06-05T11:00:00Z"
  }
}
```

### Tools untuk Tes

- `wscat`
- Postman WebSocket
- Browser console / devtools

Contoh subscribe dengan `wscat`:

```bash
wscat -c ws://localhost:8080/ws
>{ "action": "subscribe", "channel": "market.ticker", "stock": "AAPL" }
```
