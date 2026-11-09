
package main

import (
	"context"
	"net"
	"testing"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/checkoutservice/genproto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

const testBufferSize = 1024 * 1024

type testCartServer struct {
	pb.UnimplementedCartServiceServer
	cart *pb.Cart
	userID string
	emptyCalled bool
}

func (s *testCartServer) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.Cart, error) {
	s.userID = req.GetUserId()
	return s.cart, nil
}

func (s *testCartServer) EmptyCart(ctx context.Context, req *pb.EmptyCartRequest) (*pb.Empty, error) {
	s.userID = req.GetUserId()
	s.emptyCalled = true
	return &pb.Empty{}, nil
}

type testCurrencyServer struct {
	pb.UnimplementedCurrencyServiceServer
	result *pb.Money
	from *pb.Money
	toCode string
}

func (s *testCurrencyServer) Convert(ctx context.Context, req *pb.CurrencyConversionRequest) (*pb.Money, error) {
	s.from = req.GetFrom()
	s.toCode = req.GetToCode()
	return s.result, nil
}

func startTestGRPCServer(t *testing.T, register func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()

	listener := bufconn.Listen(testBufferSize)
	server := grpc.NewServer()
	register(server)

	go func() {
		if err := server.Serve(listener); err != nil {
			t.Logf("Serve stopped: %v", err)
		}
	}()

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		server.Stop()
		t.Fatalf("impossible de créer la connexion gRPC : %v", err)
	}

	t.Cleanup(func() {
		conn.Close()
		server.Stop()
		listener.Close()
	})

	return conn
}

func TestGetUserCart(t *testing.T) {
	expectedCart := &pb.Cart{
		UserId: "user-123",
		Items: []*pb.CartItem{
			{ProductId: "product-1", Quantity: 2},
		},
	}

	mock := &testCartServer{cart: expectedCart}

	conn := startTestGRPCServer(t, func(server *grpc.Server) {
		pb.RegisterCartServiceServer(server, mock)
	})

	service := &checkoutService{cartSvcConn: conn}

	items, err := service.getUserCart(context.Background(), "user-123")
	if err != nil {
		t.Fatalf("getUserCart a retourné une erreur : %v", err)
	}

	if mock.userID != "user-123" {
		t.Errorf("identifiant utilisateur incorrect : %s", mock.userID)
	}

	if len(items) != 1 {
		t.Fatalf("nombre d'articles incorrect : attendu 1, obtenu %d", len(items))
	}

	if items[0].GetProductId() != "product-1" || items[0].GetQuantity() != 2 {
		t.Errorf("article incorrect : %+v", items[0])
	}
}

func TestEmptyUserCart(t *testing.T) {
	mock := &testCartServer{}

	conn := startTestGRPCServer(t, func(server *grpc.Server) {
		pb.RegisterCartServiceServer(server, mock)
	})

	service := &checkoutService{cartSvcConn: conn}

	err := service.emptyUserCart(context.Background(), "user-456")
	if err != nil {
		t.Fatalf("emptyUserCart a retourné une erreur : %v", err)
	}

	if !mock.emptyCalled {
		t.Error("le panier n'a pas été vidé")
	}

	if mock.userID != "user-456" {
		t.Errorf("identifiant utilisateur incorrect : %s", mock.userID)
	}
}

func TestConvertCurrency(t *testing.T) {
	expectedMoney := &pb.Money{
		CurrencyCode: "EUR",
		Units: 10,
		Nanos: 500000000,
	}

	mock := &testCurrencyServer{result: expectedMoney}

	conn := startTestGRPCServer(t, func(server *grpc.Server) {
		pb.RegisterCurrencyServiceServer(server, mock)
	})

	service := &checkoutService{currencySvcConn: conn}

	amount := &pb.Money{
		CurrencyCode: "USD",
		Units: 12,
	}

	result, err := service.convertCurrency(context.Background(), amount, "EUR")
	if err != nil {
		t.Fatalf("convertCurrency a retourné une erreur : %v", err)
	}

	if mock.from.GetCurrencyCode() != "USD" {
		t.Errorf("devise source incorrecte : %s", mock.from.GetCurrencyCode())
	}

	if mock.toCode != "EUR" {
		t.Errorf("devise cible incorrecte : %s", mock.toCode)
	}

	if result.GetCurrencyCode() != "EUR" || result.GetUnits() != 10 || result.GetNanos() != 500000000 {
		t.Errorf("résultat de conversion incorrect : %+v", result)
	}
}
