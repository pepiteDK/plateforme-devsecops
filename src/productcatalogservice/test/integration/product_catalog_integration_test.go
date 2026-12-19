//go:build integration

// Tests d'intégration « boîte noire » du productcatalogservice.
//
// Le vrai binaire du service est démarré comme un processus, avec le vrai
// catalogue products.json, puis appelé via un vrai client gRPC, comme le font
// le frontend, le checkoutservice et le recommendationservice.
//
// Exécution (depuis src/productcatalogservice) :
//   go test -tags=integration -count=1 -v ./test/integration/

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/productcatalogservice/genproto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// startCatalog démarre le service (sans profiler ni traces) et renvoie une
// connexion gRPC vers celui-ci.
func startCatalog(t *testing.T) *grpc.ClientConn {
	t.Helper()
	addr := startService(t, map[string]string{"DISABLE_PROFILER": "1"})
	return dial(t, addr)
}

func ctxWithTimeout(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestIntegrationListProductsFromCatalogFile(t *testing.T) {
	client := pb.NewProductCatalogServiceClient(startCatalog(t))

	resp, err := client.ListProducts(ctxWithTimeout(t), &pb.Empty{})
	if err != nil {
		t.Fatalf("ListProducts a échoué : %v", err)
	}
	if len(resp.GetProducts()) != 9 {
		t.Fatalf("products.json contient 9 produits, obtenu %d", len(resp.GetProducts()))
	}
	for _, p := range resp.GetProducts() {
		if p.GetId() == "" || p.GetName() == "" || p.GetPriceUsd().GetCurrencyCode() != "USD" {
			t.Errorf("produit incomplet : %+v", p)
		}
	}
}

func TestIntegrationGetExistingProduct(t *testing.T) {
	client := pb.NewProductCatalogServiceClient(startCatalog(t))

	p, err := client.GetProduct(ctxWithTimeout(t), &pb.GetProductRequest{Id: "OLJCESPC7Z"})
	if err != nil {
		t.Fatalf("GetProduct a échoué : %v", err)
	}
	if p.GetName() != "Sunglasses" {
		t.Errorf("nom attendu Sunglasses, obtenu %q", p.GetName())
	}
	if p.GetPriceUsd().GetUnits() != 19 || p.GetPriceUsd().GetNanos() != 990000000 {
		t.Errorf("prix incorrect : %+v", p.GetPriceUsd())
	}
}

func TestIntegrationGetUnknownProductReturnsNotFound(t *testing.T) {
	client := pb.NewProductCatalogServiceClient(startCatalog(t))

	_, err := client.GetProduct(ctxWithTimeout(t), &pb.GetProductRequest{Id: "INCONNU"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("code attendu NotFound, obtenu %v (%v)", status.Code(err), err)
	}
}

func TestIntegrationSearchProductsIsCaseInsensitive(t *testing.T) {
	client := pb.NewProductCatalogServiceClient(startCatalog(t))

	resp, err := client.SearchProducts(ctxWithTimeout(t), &pb.SearchProductsRequest{Query: "MUG"})
	if err != nil {
		t.Fatalf("SearchProducts a échoué : %v", err)
	}
	found := false
	for _, p := range resp.GetResults() {
		if strings.EqualFold(p.GetName(), "Mug") {
			found = true
		}
	}
	if !found {
		t.Errorf("le produit Mug devrait être trouvé, résultats : %d", len(resp.GetResults()))
	}
}

func TestIntegrationCatalogHealthCheck(t *testing.T) {
	client := healthpb.NewHealthClient(startCatalog(t))

	resp, err := client.Check(ctxWithTimeout(t), &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check a échoué : %v", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("statut attendu SERVING, obtenu %v", resp.GetStatus())
	}
}
