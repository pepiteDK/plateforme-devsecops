//go:build integration

// Tests d'intégration « boîte noire » du frontend.
//
// Le vrai binaire du frontend est démarré comme un processus : vrai routeur,
// vrais middlewares, vrais templates HTML. Les services gRPC dont il dépend
// (catalogue, devises, panier, recommandations, livraison, paiement de
// commande, publicités) sont remplacés par des serveurs gRPC de test sur de
// vrais ports TCP, et leurs adresses lui sont transmises par les mêmes
// variables d'environnement qu'en production. Les tests se comportent
// ensuite comme un navigateur : requêtes HTTP, cookies, formulaires.
//
// Exécution (depuis src/frontend) :
//   go test -tags=integration -count=1 -v ./test/integration/

package integration

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"testing"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/frontend/genproto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	cookieSessionID = "shop_session-id"
	cookieCurrency  = "shop_currency"
)

// ---------- Faux services gRPC ----------

var sunglasses = &pb.Product{
	Id:          "OLJCESPC7Z",
	Name:        "Sunglasses",
	Description: "Add a modern touch to your outfits.",
	Picture:     "/static/img/products/sunglasses.jpg",
	PriceUsd:    &pb.Money{CurrencyCode: "USD", Units: 19, Nanos: 990000000},
	Categories:  []string{"accessories"},
}

type fakeCatalog struct {
	pb.UnimplementedProductCatalogServiceServer
}

func (s *fakeCatalog) ListProducts(ctx context.Context, _ *pb.Empty) (*pb.ListProductsResponse, error) {
	return &pb.ListProductsResponse{Products: []*pb.Product{sunglasses}}, nil
}

func (s *fakeCatalog) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	if req.GetId() == sunglasses.GetId() {
		return sunglasses, nil
	}
	return nil, status.Errorf(codes.NotFound, "produit %q introuvable", req.GetId())
}

type fakeCurrency struct {
	pb.UnimplementedCurrencyServiceServer
}

func (s *fakeCurrency) GetSupportedCurrencies(ctx context.Context, _ *pb.Empty) (*pb.GetSupportedCurrenciesResponse, error) {
	return &pb.GetSupportedCurrenciesResponse{CurrencyCodes: []string{"USD", "EUR", "XOF"}}, nil
}

func (s *fakeCurrency) Convert(ctx context.Context, req *pb.CurrencyConversionRequest) (*pb.Money, error) {
	return &pb.Money{CurrencyCode: req.GetToCode(), Units: req.GetFrom().GetUnits(), Nanos: req.GetFrom().GetNanos()}, nil
}

// fakeCart garde les paniers en mémoire, par identifiant de session.
type fakeCart struct {
	pb.UnimplementedCartServiceServer
	mu    sync.Mutex
	carts map[string][]*pb.CartItem
}

func (s *fakeCart) AddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.carts[req.GetUserId()] = append(s.carts[req.GetUserId()], req.GetItem())
	return &pb.Empty{}, nil
}

func (s *fakeCart) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.Cart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &pb.Cart{UserId: req.GetUserId(), Items: s.carts[req.GetUserId()]}, nil
}

func (s *fakeCart) EmptyCart(ctx context.Context, req *pb.EmptyCartRequest) (*pb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.carts, req.GetUserId())
	return &pb.Empty{}, nil
}

func (s *fakeCart) items(userID string) []*pb.CartItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.carts[userID]
}

type fakeRecommendation struct {
	pb.UnimplementedRecommendationServiceServer
}

func (s *fakeRecommendation) ListRecommendations(ctx context.Context, _ *pb.ListRecommendationsRequest) (*pb.ListRecommendationsResponse, error) {
	return &pb.ListRecommendationsResponse{ProductIds: []string{sunglasses.GetId()}}, nil
}

type fakeShipping struct {
	pb.UnimplementedShippingServiceServer
}

func (s *fakeShipping) GetQuote(ctx context.Context, _ *pb.GetQuoteRequest) (*pb.GetQuoteResponse, error) {
	return &pb.GetQuoteResponse{CostUsd: &pb.Money{CurrencyCode: "USD", Units: 8, Nanos: 990000000}}, nil
}

type fakeCheckout struct {
	pb.UnimplementedCheckoutServiceServer
	mu       sync.Mutex
	received *pb.PlaceOrderRequest
}

func (s *fakeCheckout) PlaceOrder(ctx context.Context, req *pb.PlaceOrderRequest) (*pb.PlaceOrderResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.received = req
	return &pb.PlaceOrderResponse{Order: &pb.OrderResult{
		OrderId:            "commande-001",
		ShippingTrackingId: "SN-123-456",
		ShippingCost:       &pb.Money{CurrencyCode: "USD", Units: 8, Nanos: 990000000},
		ShippingAddress:    req.GetAddress(),
		Items: []*pb.OrderItem{{
			Item: &pb.CartItem{ProductId: sunglasses.GetId(), Quantity: 1},
			Cost: sunglasses.GetPriceUsd(),
		}},
	}}, nil
}

func (s *fakeCheckout) request() *pb.PlaceOrderRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.received
}

type fakeAd struct {
	pb.UnimplementedAdServiceServer
}

func (s *fakeAd) GetAds(ctx context.Context, _ *pb.AdRequest) (*pb.AdResponse, error) {
	return &pb.AdResponse{Ads: []*pb.Ad{{RedirectUrl: "/product/OLJCESPC7Z", Text: "Sunglasses for sale"}}}, nil
}

// ---------- Environnement de test ----------

type frontendEnv struct {
	baseURL  string
	client   *http.Client
	cart     *fakeCart
	checkout *fakeCheckout
}

func newFrontendEnv(t *testing.T) *frontendEnv {
	t.Helper()

	env := &frontendEnv{
		cart:     &fakeCart{carts: map[string][]*pb.CartItem{}},
		checkout: &fakeCheckout{},
	}

	addr := startService(t, map[string]string{
		"LISTEN_ADDR": "127.0.0.1",
		"PRODUCT_CATALOG_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterProductCatalogServiceServer(s, &fakeCatalog{})
		}),
		"CURRENCY_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterCurrencyServiceServer(s, &fakeCurrency{})
		}),
		"CART_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterCartServiceServer(s, env.cart)
		}),
		"RECOMMENDATION_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterRecommendationServiceServer(s, &fakeRecommendation{})
		}),
		"SHIPPING_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterShippingServiceServer(s, &fakeShipping{})
		}),
		"CHECKOUT_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterCheckoutServiceServer(s, env.checkout)
		}),
		"AD_SERVICE_ADDR": startFakeGRPCServer(t, func(s *grpc.Server) {
			pb.RegisterAdServiceServer(s, &fakeAd{})
		}),
		// Variable obligatoire, mais l'assistant n'est pas utilisé ici.
		"SHOPPING_ASSISTANT_SERVICE_ADDR": "127.0.0.1:1",
	})

	jar, _ := cookiejar.New(nil)
	env.baseURL = "http://" + addr
	env.client = &http.Client{
		Jar: jar,
		// On vérifie les redirections (302) au lieu de les suivre.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return env
}

func (e *frontendEnv) cookie(t *testing.T, name string) string {
	t.Helper()
	u, _ := url.Parse(e.baseURL)
	for _, c := range e.client.Jar.Cookies(u) {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func (e *frontendEnv) get(t *testing.T, path string) (int, string) {
	t.Helper()
	resp, err := e.client.Get(e.baseURL + path)
	if err != nil {
		t.Fatalf("GET %s impossible : %v", path, err)
	}
	return resp.StatusCode, readBody(t, resp)
}

func (e *frontendEnv) post(t *testing.T, path string, form url.Values) *http.Response {
	t.Helper()
	resp, err := e.client.PostForm(e.baseURL+path, form)
	if err != nil {
		t.Fatalf("POST %s impossible : %v", path, err)
	}
	return resp
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("lecture de la réponse impossible : %v", err)
	}
	return string(b)
}

// ---------- Tests ----------

func TestIntegrationHealthEndpoint(t *testing.T) {
	env := newFrontendEnv(t)

	code, body := env.get(t, "/_healthz")
	if code != http.StatusOK || body != "ok" {
		t.Errorf("réponse inattendue : %d %q", code, body)
	}
}

func TestIntegrationHomePageListsCatalogProducts(t *testing.T) {
	env := newFrontendEnv(t)

	code, body := env.get(t, "/")
	if code != http.StatusOK {
		t.Fatalf("statut attendu 200, obtenu %d", code)
	}
	if !strings.Contains(body, "Sunglasses") {
		t.Error("la page d'accueil ne liste pas les produits du catalogue")
	}
	if env.cookie(t, cookieSessionID) == "" {
		t.Error("aucun cookie de session n'a été attribué")
	}
}

func TestIntegrationProductPageAndProductMeta(t *testing.T) {
	env := newFrontendEnv(t)

	code, body := env.get(t, "/product/OLJCESPC7Z")
	if code != http.StatusOK || !strings.Contains(body, "Sunglasses") {
		t.Errorf("page produit incorrecte : statut %d", code)
	}

	code, body = env.get(t, "/product-meta/OLJCESPC7Z")
	var product struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(body), &product); err != nil || code != http.StatusOK {
		t.Fatalf("JSON du produit invalide (statut %d) : %v", code, err)
	}
	if product.Name != "Sunglasses" {
		t.Errorf("nom attendu Sunglasses, obtenu %q", product.Name)
	}
}

func TestIntegrationCartJourney(t *testing.T) {
	env := newFrontendEnv(t)

	// 1. Ajout au panier
	resp := env.post(t, "/cart", url.Values{"product_id": {"OLJCESPC7Z"}, "quantity": {"3"}})
	readBody(t, resp)
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/cart" {
		t.Fatalf("redirection vers /cart attendue, obtenu %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	session := env.cookie(t, cookieSessionID)
	if items := env.cart.items(session); len(items) != 1 || items[0].GetQuantity() != 3 {
		t.Fatalf("panier de la session incorrect : %+v", items)
	}

	// 2. Affichage du panier (prix, frais de livraison)
	code, body := env.get(t, "/cart")
	if code != http.StatusOK || !strings.Contains(body, "Sunglasses") {
		t.Errorf("page panier incorrecte : statut %d", code)
	}

	// 3. Vidage du panier
	resp = env.post(t, "/cart/empty", url.Values{})
	readBody(t, resp)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("redirection attendue, obtenu %d", resp.StatusCode)
	}
	if len(env.cart.items(session)) != 0 {
		t.Error("le panier aurait dû être vidé")
	}
}

func TestIntegrationAddToCartRejectsInvalidQuantity(t *testing.T) {
	env := newFrontendEnv(t)

	resp := env.post(t, "/cart", url.Values{"product_id": {"OLJCESPC7Z"}, "quantity": {"0"}})
	readBody(t, resp)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("statut attendu 422, obtenu %d", resp.StatusCode)
	}
}

func TestIntegrationPlaceOrderSendsRequestToCheckout(t *testing.T) {
	env := newFrontendEnv(t)
	env.get(t, "/") // obtient un cookie de session

	resp := env.post(t, "/cart/checkout", url.Values{
		"email":                        {"client@example.com"},
		"street_address":               {"1 Avenue Cheikh Anta Diop"},
		"zip_code":                     {"10700"},
		"city":                         {"Dakar"},
		"state":                        {"Dakar"},
		"country":                      {"Senegal"},
		"credit_card_number":           {"4432801561520454"},
		"credit_card_expiration_month": {"1"},
		"credit_card_expiration_year":  {"2039"},
		"credit_card_cvv":              {"672"},
	})
	body := readBody(t, resp)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("statut attendu 200, obtenu %d", resp.StatusCode)
	}
	if !strings.Contains(body, "commande-001") || !strings.Contains(body, "SN-123-456") {
		t.Error("la page de confirmation n'affiche pas la commande")
	}

	req := env.checkout.request()
	if req == nil {
		t.Fatal("le checkoutservice n'a pas été appelé")
	}
	if req.GetUserId() != env.cookie(t, cookieSessionID) || req.GetEmail() != "client@example.com" || req.GetAddress().GetCity() != "Dakar" {
		t.Errorf("commande transmise incorrecte : %+v", req)
	}
}

func TestIntegrationSetCurrencyStoresCookie(t *testing.T) {
	env := newFrontendEnv(t)

	resp := env.post(t, "/setCurrency", url.Values{"currency_code": {"EUR"}})
	readBody(t, resp)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("redirection attendue, obtenu %d", resp.StatusCode)
	}
	if env.cookie(t, cookieCurrency) != "EUR" {
		t.Error("le cookie de devise EUR n'a pas été enregistré")
	}
}
