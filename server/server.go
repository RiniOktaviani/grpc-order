// Package server berisi implementasi gRPC server untuk OrderService.
//
// Cara kerja gRPC server:
// 1. Server mendaftarkan implementasi service ke gRPC framework
// 2. gRPC framework listen di TCP port
// 3. Saat client memanggil RPC, framework menerima request,
//    decode dari binary (protobuf), lalu panggil method yang sesuai
// 4. Return value di-encode kembali ke binary dan dikirim ke client
package server

import (
	"context"
	"fmt"
	"sync"

	pb "grpc-order/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// OrderServer adalah implementasi dari interface pb.OrderServiceServer
// yang di-generate otomatis oleh protoc dari file .proto
type OrderServer struct {
	// Embed UnimplementedOrderServiceServer agar forward-compatible:
	// kalau proto nanti tambah method baru, server tidak langsung error
	pb.UnimplementedOrderServiceServer

	mu     sync.RWMutex        // mutex untuk thread-safe access
	orders map[string]*pb.Order // in-memory storage: id -> Order
	nextID int                  // auto-increment ID counter
}

// NewOrderServer membuat instance OrderServer baru
func NewOrderServer() *OrderServer {
	return &OrderServer{
		orders: make(map[string]*pb.Order),
	}
}

// CreateOrder membuat order baru dan menyimpannya ke in-memory store.
// Dipanggil oleh gRPC framework saat client memanggil rpc CreateOrder.
func (s *OrderServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	// Validasi input
	if req.Item == "" {
		// Kembalikan gRPC error dengan status code yang sesuai
		// (bukan HTTP status code, tapi gRPC status code)
		return nil, status.Error(codes.InvalidArgument, "item tidak boleh kosong")
	}
	if req.Quantity <= 0 {
		return nil, status.Error(codes.InvalidArgument, "quantity harus lebih dari 0")
	}
	if req.Price <= 0 {
		return nil, status.Error(codes.InvalidArgument, "price harus lebih dari 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	id := fmt.Sprintf("ORD-%03d", s.nextID)

	order := &pb.Order{
		Id:       id,
		Item:     req.Item,
		Quantity: req.Quantity,
		Price:    req.Price,
		Status:   "pending",
	}

	s.orders[id] = order

	fmt.Printf("[SERVER] CreateOrder: %s - %s x%d @ %.2f\n", id, order.Item, order.Quantity, order.Price)

	return &pb.CreateOrderResponse{
		Order:   order,
		Message: fmt.Sprintf("Order %s berhasil dibuat", id),
	}, nil
}

// GetOrder mengambil order berdasarkan ID.
func (s *OrderServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id tidak boleh kosong")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	order, exists := s.orders[req.Id]
	if !exists {
		// codes.NotFound setara dengan HTTP 404
		return nil, status.Errorf(codes.NotFound, "order dengan id '%s' tidak ditemukan", req.Id)
	}

	fmt.Printf("[SERVER] GetOrder: %s\n", req.Id)

	return &pb.GetOrderResponse{Order: order}, nil
}

// ListOrders mengembalikan semua order yang ada.
func (s *OrderServer) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]*pb.Order, 0, len(s.orders))
	for _, o := range s.orders {
		orders = append(orders, o)
	}

	fmt.Printf("[SERVER] ListOrders: mengembalikan %d order\n", len(orders))

	return &pb.ListOrdersResponse{Orders: orders}, nil
}

// DeleteOrder menghapus order berdasarkan ID.
func (s *OrderServer) DeleteOrder(ctx context.Context, req *pb.DeleteOrderRequest) (*pb.DeleteOrderResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id tidak boleh kosong")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[req.Id]; !exists {
		return nil, status.Errorf(codes.NotFound, "order dengan id '%s' tidak ditemukan", req.Id)
	}

	delete(s.orders, req.Id)

	fmt.Printf("[SERVER] DeleteOrder: %s dihapus\n", req.Id)

	return &pb.DeleteOrderResponse{
		Message: fmt.Sprintf("Order %s berhasil dihapus", req.Id),
	}, nil
}
