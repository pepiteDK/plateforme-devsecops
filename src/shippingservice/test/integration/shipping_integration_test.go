//go:build integration

// Tests d'intégration « boîte noire » du shippingservice.
//
// Le vrai binaire du service est démarré comme un processus, puis appelé via
// un vrai client gRPC, comme le font le frontend et le checkoutservice.
//
// Exécution (depuis src/shippingservice) :
//   go test -tags=integration -count=1 -v ./test/integration/

package integration

import (
	"context"
	"regexp"
	"testing"
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/shippingservice/genproto"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

var dakarAddress = &pb.Address{
	StreetAddress: "1 Avenue Cheikh Anta Diop",
	City:          "Dakar",
	State:         "Dakar",
	Country:       "Senegal",
	ZipCode:       10700,
}

// startShipping démarre le service (sans profiler, traces ni statistiques)
// et renvoie une connexion gRPC vers celui-ci.
func startShipping(t *testing.T) *grpc.ClientConn {
	t.Helper()
	addr := startService(t, map[string]string{
		"DISABLE_PROFILER": "1",
		"DISABLE_TRACING":  "1",
		"DISABLE_STATS":    "1",
	})
	return dial(t, addr)
}

func ctxWithTimeout(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestIntegrationGetQuote(t *testing.T) {
	client := pb.NewShippingServiceClient(startShipping(t))

	resp, err := client.GetQuote(ctxWithTimeout(t), &pb.GetQuoteRequest{
		Address: dakarAddress,
		Items: []*pb.CartItem{
			{ProductId: "OLJCESPC7Z", Quantity: 2},
			{ProductId: "66VCHSJNUP", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("GetQuote a échoué : %v", err)
	}
	if cost := resp.GetCostUsd(); cost.GetCurrencyCode() != "USD" || cost.GetUnits() != 8 || cost.GetNanos() != 990000000 {
		t.Errorf("devis attendu 8.99 USD, obtenu %+v", cost)
	}
}

func TestIntegrationGetQuoteEmptyCartIsFree(t *testing.T) {
	client := pb.NewShippingServiceClient(startShipping(t))

	resp, err := client.GetQuote(ctxWithTimeout(t), &pb.GetQuoteRequest{Address: dakarAddress})
	if err != nil {
		t.Fatalf("GetQuote a échoué : %v", err)
	}
	if resp.GetCostUsd().GetUnits() != 0 || resp.GetCostUsd().GetNanos() != 0 {
		t.Errorf("un panier vide doit être livré gratuitement, obtenu %+v", resp.GetCostUsd())
	}
}

func TestIntegrationShipOrderReturnsUniqueTrackingIds(t *testing.T) {
	client := pb.NewShippingServiceClient(startShipping(t))
	pattern := regexp.MustCompile(`^[A-Z]{2}-\d+-\d+$`)
	req := &pb.ShipOrderRequest{
		Address: dakarAddress,
		Items:   []*pb.CartItem{{ProductId: "OLJCESPC7Z", Quantity: 1}},
	}

	first, err := client.ShipOrder(ctxWithTimeout(t), req)
	if err != nil {
		t.Fatalf("ShipOrder a échoué : %v", err)
	}
	second, err := client.ShipOrder(ctxWithTimeout(t), req)
	if err != nil {
		t.Fatalf("ShipOrder a échoué : %v", err)
	}

	for _, id := range []string{first.GetTrackingId(), second.GetTrackingId()} {
		if !pattern.MatchString(id) {
			t.Errorf("format de numéro de suivi invalide : %q", id)
		}
	}
	if first.GetTrackingId() == second.GetTrackingId() {
		t.Errorf("deux envois ont reçu le même numéro de suivi : %q", first.GetTrackingId())
	}
}

func TestIntegrationShippingHealthCheck(t *testing.T) {
	client := healthpb.NewHealthClient(startShipping(t))

	resp, err := client.Check(ctxWithTimeout(t), &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check a échoué : %v", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("statut attendu SERVING, obtenu %v", resp.GetStatus())
	}
}
