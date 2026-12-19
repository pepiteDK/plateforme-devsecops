//go:build integration

// Tests d'intégration « boîte noire » du checkoutservice.
//
// Le vrai binaire du service est démarré comme un processus. Ses six services
// dépendants (panier, catalogue, devises, livraison, paiement, e-mail) sont
// remplacés par des serveurs gRPC de test sur de vrais ports TCP, et leurs
// adresses lui sont transmises par les mêmes variables d'environnement qu'en
// production (CART_SERVICE_ADDR, PAYMENT_SERVICE_ADDR...). Les tests passent
// ensuite des commandes via un vrai client gRPC, comme le fait le frontend.
//
// Exécution (depuis src/checkoutservice) :
//   go test -tags=integration -count=1 -v ./test/integration/

package integration

import (
	"context"
	"sync"
	"testing"
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/checkoutservice/genproto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// ---------- Faux services dépendants ----------

type fakeCart struct {
	pb.UnimplementedCartServiceServer
	mu          sync.Mutex
	items       []*pb.CartItem
	emptiedUser string
}

func (s *fakeCart) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.Cart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &pb.Cart{UserId: req.GetUserId(), Items: s.items}, nil
}

func (s *fakeCart) EmptyCart(ctx context.Context, req *pb.EmptyCartRequest) (*pb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emptiedUser = req.GetUserId()
	return &pb.Empty{}, nil
}

func (s *fakeCart) emptied() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.emptiedUser
}

type fakeCatalog struct {
	pb.UnimplementedProductCatalogServiceServer
}

func (s *fakeCatalog) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	if req.GetId() == "OLJCESPC7Z" {
		return &pb.Product{
			Id:       "OLJCESPC7Z",
			Name:     "Sunglasses",
			PriceUsd: &pb.Money{CurrencyCode: "USD", Units: 10, Nanos: 500000000},
		}, nil
	}
	return nil, status.Errorf(codes.NotFound, "produit %q introuvable", req.GetId())
}

// fakeCurrency convertit avec un taux de 1 : seul le code devise change,
// ce qui rend les totaux faciles à vérifier.
type fakeCurrency struct {
	pb.UnimplementedCurrencyServiceServer
}

func (s *fakeCurrency) Convert(ctx context.Context, req *pb.CurrencyConversionRequest) (*pb.Money, error) {
	return &pb.Money{
		CurrencyCode: req.GetToCode(),
		Units:        req.GetFrom().GetUnits(),
		Nanos:        req.GetFrom().GetNanos(),
	}, nil
}

type fakeShipping struct {
	pb.UnimplementedShippingServiceServer
	mu        sync.Mutex
	shippedTo *pb.Address
}

func (s *fakeShipping) GetQuote(ctx context.Context, req *pb.GetQuoteRequest) (*pb.GetQuoteResponse, error) {
	return &pb.GetQuoteResponse{CostUsd: &pb.Money{CurrencyCode: "USD", Units: 8, Nanos: 990000000}}, nil
}

func (s *fakeShipping) ShipOrder(ctx context.Context, req *pb.ShipOrderRequest) (*pb.ShipOrderResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shippedTo = req.GetAddress()
	return &pb.ShipOrderResponse{TrackingId: "TR-123456"}, nil
}

func (s *fakeShipping) address() *pb.Address {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shippedTo
}

type fakePayment struct {
	pb.UnimplementedPaymentServiceServer
	mu      sync.Mutex
	fail    bool
	called  bool
	charged *pb.Money
}

func (s *fakePayment) Charge(ctx context.Context, req *pb.ChargeRequest) (*pb.ChargeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.called = true
	if s.fail {
		return nil, status.Error(codes.InvalidArgument, "carte refusée")
	}
	s.charged = req.GetAmount()
	return &pb.ChargeResponse{TransactionId: "tx-789"}, nil
}

func (s *fakePayment) state() (bool, *pb.Money) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.called, s.charged
}

type fakeEmail struct {
	pb.UnimplementedEmailServiceServer
	mu      sync.Mutex
	sentTo  string
	orderID string
}

func (s *fakeEmail) SendOrderConfirmation(ctx context.Context, req *pb.SendOrderConfirmationRequest) (*pb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sentTo = req.GetEmail()
	s.orderID = req.GetOrder().GetOrderId()
	return &pb.Empty{}, nil
}

func (s *fakeEmail) state() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sentTo, s.orderID
}

// ---------- Environnement de test ----------

type checkoutEnv struct {
	addr     string
	cart     *fakeCart
	shipping *fakeShipping
	payment  *fakePayment
	email    *fakeEmail
}

func newCheckoutEnv(t *testing.T, cartItems []*pb.CartItem, paymentFails bool) *checkoutEnv {
	t.Helper()

	env := &checkoutEnv{
		cart:     &fakeCart{items: cartItems},
		shipping: &fakeShipping{},
		payment:  &fakePayment{fail: paymentFails},
		email:    &fakeEmail{},
	}

	env.addr = startService(t, map[string]string{
		"CART_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterCartServiceServer(s, env.cart)
		}),
		"PRODUCT_CATALOG_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterProductCatalogServiceServer(s, &fakeCatalog{})
		}),
		"CURRENCY_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterCurrencyServiceServer(s, &fakeCurrency{})
		}),
		"SHIPPING_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterShippingServiceServer(s, env.shipping)
		}),
		"PAYMENT_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterPaymentServiceServer(s, env.payment)
		}),
		"EMAIL_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterEmailServiceServer(s, env.email)
		}),
	})
	return env
}

func (e *checkoutEnv) placeOrder(t *testing.T) (*pb.PlaceOrderResponse, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return pb.NewCheckoutServiceClient(dial(t, e.addr)).PlaceOrder(ctx, &pb.PlaceOrderRequest{
		UserId:       "user-42",
		UserCurrency: "EUR",
		Email:        "client@example.com",
		Address: &pb.Address{
			StreetAddress: "1 Avenue Cheikh Anta Diop",
			City:          "Dakar",
			Country:       "Senegal",
			ZipCode:       10700,
		},
		CreditCard: &pb.CreditCardInfo{
			CreditCardNumber:          "4432801561520454",
			CreditCardCvv:             672,
			CreditCardExpirationYear:  2039,
			CreditCardExpirationMonth: 1,
		},
	})
}

// ---------- Tests ----------

func TestIntegrationPlaceOrderCompleteFlow(t *testing.T) {
	env := newCheckoutEnv(t, []*pb.CartItem{{ProductId: "OLJCESPC7Z", Quantity: 2}}, false)

	resp, err := env.placeOrder(t)
	if err != nil {
		t.Fatalf("PlaceOrder a échoué : %v", err)
	}

	order := resp.GetOrder()
	if order.GetOrderId() == "" {
		t.Error("l'identifiant de commande est vide")
	}
	if order.GetShippingTrackingId() != "TR-123456" {
		t.Errorf("numéro de suivi incorrect : %q", order.GetShippingTrackingId())
	}
	if len(order.GetItems()) != 1 {
		t.Fatalf("nombre d'articles incorrect : attendu 1, obtenu %d", len(order.GetItems()))
	}
	if cost := order.GetItems()[0].GetCost(); cost.GetCurrencyCode() != "EUR" || cost.GetUnits() != 10 || cost.GetNanos() != 500000000 {
		t.Errorf("prix unitaire converti incorrect : %+v", cost)
	}

	// Total débité = 2 x 10,50 + 8,99 de livraison = 29,99 EUR
	if _, charged := env.payment.state(); charged.GetCurrencyCode() != "EUR" || charged.GetUnits() != 29 || charged.GetNanos() != 990000000 {
		t.Errorf("montant débité incorrect : %+v", charged)
	}
	if got := env.cart.emptied(); got != "user-42" {
		t.Errorf("le panier de user-42 n'a pas été vidé (vidé : %q)", got)
	}
	if got := env.shipping.address(); got.GetCity() != "Dakar" {
		t.Errorf("adresse de livraison incorrecte : %+v", got)
	}
	if sentTo, orderID := env.email.state(); sentTo != "client@example.com" || orderID != order.GetOrderId() {
		t.Errorf("e-mail de confirmation incorrect : destinataire %q, commande %q", sentTo, orderID)
	}
}

func TestIntegrationPlaceOrderPaymentFailure(t *testing.T) {
	env := newCheckoutEnv(t, []*pb.CartItem{{ProductId: "OLJCESPC7Z", Quantity: 1}}, true)

	_, err := env.placeOrder(t)
	if status.Code(err) != codes.Internal {
		t.Fatalf("code d'erreur attendu Internal, obtenu %v (%v)", status.Code(err), err)
	}
	if env.cart.emptied() != "" {
		t.Error("le panier ne doit pas être vidé si le paiement échoue")
	}
	if sentTo, _ := env.email.state(); sentTo != "" {
		t.Error("aucun e-mail ne doit être envoyé si le paiement échoue")
	}
}

func TestIntegrationPlaceOrderUnknownProduct(t *testing.T) {
	env := newCheckoutEnv(t, []*pb.CartItem{{ProductId: "PRODUIT-INEXISTANT", Quantity: 1}}, false)

	_, err := env.placeOrder(t)
	if status.Code(err) != codes.Internal {
		t.Fatalf("code d'erreur attendu Internal, obtenu %v (%v)", status.Code(err), err)
	}
	if called, _ := env.payment.state(); called {
		t.Error("le paiement ne doit pas être tenté si un produit est introuvable")
	}
}

func TestIntegrationPlaceOrderEmptyCart(t *testing.T) {
	env := newCheckoutEnv(t, nil, false)

	resp, err := env.placeOrder(t)
	if err != nil {
		t.Fatalf("PlaceOrder a échoué : %v", err)
	}
	if len(resp.GetOrder().GetItems()) != 0 {
		t.Errorf("aucun article attendu, obtenu %d", len(resp.GetOrder().GetItems()))
	}
	// Seuls les frais de livraison sont débités : 8,99 EUR
	if _, charged := env.payment.state(); charged.GetUnits() != 8 || charged.GetNanos() != 990000000 {
		t.Errorf("montant débité incorrect : %+v", charged)
	}
}

func TestIntegrationCheckoutHealthCheck(t *testing.T) {
	env := newCheckoutEnv(t, nil, false)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := healthpb.NewHealthClient(dial(t, env.addr)).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check a échoué : %v", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("statut attendu SERVING, obtenu %v", resp.GetStatus())
	}
}
