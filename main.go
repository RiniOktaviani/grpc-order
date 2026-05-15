// main.go adalah entry point untuk menjalankan gRPC server.
//
// Alur kerja gRPC secara keseluruhan:
//
//  [CLIENT]                          [SERVER]
//    |                                  |
//    |  1. Buat koneksi TCP ke :50051   |
//    |--------------------------------->|
//    |                                  |
//    |  2. Kirim request (binary/protobuf)
//    |  Method: /order.OrderService/CreateOrder
//    |  Body: {item:"Laptop", quantity:1, price:15000000}
//    |--------------------------------->|
//    |                                  |  3. Decode binary -> Go struct
//    |                                  |  4. Panggil CreateOrder()
//    |                                  |  5. Encode response -> binary
//    |  6. Terima response              |
//    |<---------------------------------|
//    |  {order:{id:"ORD-001",...}, message:"..."}
//
// Semua serialisasi/deserialisasi ditangani otomatis oleh gRPC + protobuf.
// Developer hanya perlu implement logic di method handler.
package main

import (
	"fmt"
	"log"
	"net"

	pb "grpc-order/pb"
	"grpc-order/server"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const port = ":50051"

func main() {
	// 1. Buat TCP listener di port 50051
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Gagal listen: %v", err)
	}

	// 2. Buat gRPC server instance
	// Di sini bisa ditambahkan interceptors (middleware) seperti logging, auth, dll
	grpcServer := grpc.NewServer()

	// 3. Daftarkan implementasi OrderService ke gRPC server
	// pb.RegisterOrderServiceServer adalah fungsi yang di-generate oleh protoc
	orderServer := server.NewOrderServer()
	pb.RegisterOrderServiceServer(grpcServer, orderServer)

	// 4. Aktifkan reflection — berguna untuk tools seperti grpcurl dan Postman
	// agar bisa discover service tanpa perlu file .proto
	reflection.Register(grpcServer)

	fmt.Printf("=== gRPC Order Service ===\n")
	fmt.Printf("Server berjalan di port %s\n", port)
	fmt.Printf("Gunakan: go run client/main.go\n\n")

	// 5. Mulai serve — blocking, menunggu koneksi masuk
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Gagal serve: %v", err)
	}
}
