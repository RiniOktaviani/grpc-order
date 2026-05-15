// client/main.go adalah contoh gRPC client yang memanggil semua method
// di OrderService.
//
// Client menggunakan "stub" yang di-generate oleh protoc.
// Stub adalah wrapper yang membuat pemanggilan RPC terasa seperti
// memanggil fungsi lokal biasa, padahal sebenarnya:
//   1. Argument di-serialize ke binary (protobuf)
//   2. Dikirim lewat HTTP/2 ke server
//   3. Server proses dan kirim response
//   4. Response di-deserialize kembali ke Go struct
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "grpc-order/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const serverAddr = "localhost:50051"

func main() {
	// 1. Buat koneksi ke gRPC server
	// grpc.WithTransportCredentials(insecure.NewCredentials()) = tanpa TLS (untuk development)
	conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Gagal konek ke server: %v", err)
	}
	defer conn.Close()

	// 2. Buat client stub dari koneksi
	// pb.NewOrderServiceClient adalah fungsi yang di-generate oleh protoc
	client := pb.NewOrderServiceClient(conn)

	fmt.Println("=== gRPC Order Client ===")
	fmt.Printf("Terhubung ke %s\n\n", serverAddr)

	// -------------------------------------------------------
	// CREATE ORDER
	// -------------------------------------------------------
	fmt.Println("--- 1. CreateOrder ---")
	orders := []struct {
		item     string
		quantity int32
		price    float64
	}{
		{"Laptop Gaming", 1, 15000000},
		{"Mouse Wireless", 2, 350000},
		{"Keyboard Mechanical", 1, 800000},
	}

	var createdIDs []string
	for _, o := range orders {
		resp, err := createOrder(client, o.item, o.quantity, o.price)
		if err != nil {
			log.Printf("Error CreateOrder: %v", err)
			continue
		}
		createdIDs = append(createdIDs, resp.Order.Id)
		fmt.Printf("  ✓ %s | %s x%d @ Rp%.0f | Status: %s\n",
			resp.Order.Id, resp.Order.Item, resp.Order.Quantity, resp.Order.Price, resp.Order.Status)
	}

	// -------------------------------------------------------
	// GET ORDER
	// -------------------------------------------------------
	fmt.Println("\n--- 2. GetOrder ---")
	if len(createdIDs) > 0 {
		resp, err := getOrder(client, createdIDs[0])
		if err != nil {
			log.Printf("Error GetOrder: %v", err)
		} else {
			fmt.Printf("  ✓ Ditemukan: %s - %s\n", resp.Order.Id, resp.Order.Item)
		}
	}

	// Test GetOrder dengan ID yang tidak ada
	_, err = getOrder(client, "ORD-999")
	if err != nil {
		// Cara mengambil gRPC status code dari error
		st, _ := status.FromError(err)
		fmt.Printf("  ✗ GetOrder ORD-999: [%s] %s\n", st.Code(), st.Message())
	}

	// -------------------------------------------------------
	// LIST ORDERS
	// -------------------------------------------------------
	fmt.Println("\n--- 3. ListOrders ---")
	listResp, err := listOrders(client)
	if err != nil {
		log.Printf("Error ListOrders: %v", err)
	} else {
		fmt.Printf("  Total order: %d\n", len(listResp.Orders))
		for _, o := range listResp.Orders {
			fmt.Printf("  - %s | %s | Rp%.0f\n", o.Id, o.Item, o.Price)
		}
	}

	// -------------------------------------------------------
	// DELETE ORDER
	// -------------------------------------------------------
	fmt.Println("\n--- 4. DeleteOrder ---")
	if len(createdIDs) > 1 {
		delResp, err := deleteOrder(client, createdIDs[1])
		if err != nil {
			log.Printf("Error DeleteOrder: %v", err)
		} else {
			fmt.Printf("  ✓ %s\n", delResp.Message)
		}
	}

	// List lagi setelah delete
	fmt.Println("\n--- 5. ListOrders setelah delete ---")
	listResp, err = listOrders(client)
	if err != nil {
		log.Printf("Error ListOrders: %v", err)
	} else {
		fmt.Printf("  Total order: %d\n", len(listResp.Orders))
		for _, o := range listResp.Orders {
			fmt.Printf("  - %s | %s\n", o.Id, o.Item)
		}
	}
}

// Helper functions — masing-masing menunjukkan cara memanggil satu RPC

func createOrder(client pb.OrderServiceClient, item string, qty int32, price float64) (*pb.CreateOrderResponse, error) {
	// Context dengan timeout: request akan dibatalkan jika > 5 detik
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.CreateOrder(ctx, &pb.CreateOrderRequest{
		Item:     item,
		Quantity: qty,
		Price:    price,
	})
}

func getOrder(client pb.OrderServiceClient, id string) (*pb.GetOrderResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.GetOrder(ctx, &pb.GetOrderRequest{Id: id})
}

func listOrders(client pb.OrderServiceClient) (*pb.ListOrdersResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.ListOrders(ctx, &pb.ListOrdersRequest{})
}

func deleteOrder(client pb.OrderServiceClient, id string) (*pb.DeleteOrderResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.DeleteOrder(ctx, &pb.DeleteOrderRequest{Id: id})
}
