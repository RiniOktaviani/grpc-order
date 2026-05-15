# gRPC Order Service

Project ini mendemonstrasikan cara kerja gRPC dari awal sampai jalan.

---

## Apa itu gRPC?

gRPC adalah framework Remote Procedure Call (RPC) buatan Google.
Intinya: **memanggil fungsi di server seolah-olah fungsi lokal**.

```
[CLIENT]                    [SERVER]
  |                            |
  | client.CreateOrder(req) -->|
  |                            | func CreateOrder(req) {
  |                            |   // logic di sini
  |                            | }
  |<-- response ---------------|
```

**Bedanya dengan REST API:**

| | REST | gRPC |
|---|---|---|
| Protocol | HTTP/1.1 | HTTP/2 |
| Format data | JSON (text) | Protobuf (binary) |
| Kontrak API | Opsional (OpenAPI) | Wajib (.proto file) |
| Performa | Lebih lambat | Lebih cepat (~7x) |
| Streaming | Tidak native | Native support |

---

## Alur Kerja gRPC

```
1. Tulis kontrak di .proto file
        ↓
2. Generate kode dengan protoc
        ↓
3. Implement server (isi logic)
        ↓
4. Buat client (pakai generated stub)
        ↓
5. Client panggil RPC → protobuf encode → kirim via HTTP/2
   → server decode → jalankan handler → encode response → kirim balik
```

---

## Struktur Project

```
grpc-order/
├── proto/
│   └── order.proto       # 1. Kontrak: definisi service & message
├── pb/                   # 2. Generated code (jangan edit manual!)
│   ├── order.pb.go       #    - struct untuk setiap message
│   └── order_grpc.pb.go  #    - interface server & client stub
├── server/
│   └── server.go         # 3. Implementasi server (logic bisnis)
├── client/
│   └── main.go           # 4. Contoh client
├── main.go               # Entry point server
└── go.mod
```

---

## Cara Jalankan

**Terminal 1 — jalankan server:**
```bash
go run main.go
```

**Terminal 2 — jalankan client:**
```bash
go run client/main.go
```

---

## Regenerate Protobuf

Kalau ada perubahan di `proto/order.proto`:

```bash
# Install tools (sekali saja)
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate (jalankan dari folder grpc-order/)
protoc \
  --go_out=pb --go_opt=paths=source_relative \
  --go-grpc_out=pb --go-grpc_opt=paths=source_relative \
  proto/order.proto
```

---

## gRPC Status Codes

gRPC punya status code sendiri (bukan HTTP):

| Code | Arti | Setara HTTP |
|---|---|---|
| `OK` | Sukses | 200 |
| `InvalidArgument` | Input tidak valid | 400 |
| `NotFound` | Data tidak ditemukan | 404 |
| `AlreadyExists` | Data sudah ada | 409 |
| `Internal` | Error server | 500 |
| `Unauthenticated` | Belum login | 401 |
| `PermissionDenied` | Tidak punya akses | 403 |
