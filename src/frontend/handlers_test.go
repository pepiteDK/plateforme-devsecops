
package main

import (
    "context"
    "net/http"
    "net/http/httptest"
    "testing"

    pb "github.com/GoogleCloudPlatform/microservices-demo/src/frontend/genproto"
)

func TestCurrentCurrency(t *testing.T) {
	tests := []struct {
		name     string
		cookie   *http.Cookie
		expected string
	}{
		{name: "default currency", expected: "USD"},
		{name: "custom currency", cookie: &http.Cookie{Name: cookieCurrency, Value: "EUR"}, expected: "EUR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookie != nil {
				r.AddCookie(tt.cookie)
			}

			if got := currentCurrency(r); got != tt.expected {
				t.Errorf("currentCurrency() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestSessionID(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		expected string
	}{
		{name: "missing session ID", expected: ""},
		{name: "session ID present", value: "session-123", expected: "session-123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.value != nil {
				ctx = context.WithValue(ctx, ctxKeySessionID{}, tt.value)
			}

			r := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)

			if got := sessionID(r); got != tt.expected {
				t.Errorf("sessionID() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestCartIDs(t *testing.T) {
	cart := []*pb.CartItem{
		{ProductId: "product-1", Quantity: 2},
		{ProductId: "product-2", Quantity: 1},
	}

	got := cartIDs(cart)
	expected := []string{"product-1", "product-2"}

	if len(got) != len(expected) {
		t.Fatalf("cartIDs() returned %d IDs, want %d", len(got), len(expected))
	}

	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("cartIDs()[%d] = %q, want %q", i, got[i], expected[i])
		}
	}
}

func TestCartSize(t *testing.T) {
	cart := []*pb.CartItem{
		{ProductId: "product-1", Quantity: 2},
		{ProductId: "product-2", Quantity: 3},
	}

	if got := cartSize(cart); got != 5 {
		t.Errorf("cartSize() = %d, want 5", got)
	}
}

func TestRenderMoney(t *testing.T) {
	money := pb.Money{
		CurrencyCode: "USD",
		Units:        12,
		Nanos:        500000000,
	}

	if got := renderMoney(money); got != "$12.50" {
		t.Errorf("renderMoney() = %q, want %q", got, "$12.50")
	}
}

func TestRenderCurrencyLogo(t *testing.T) {
	tests := []struct {
		code     string
		expected string
	}{
		{"USD", "$"},
		{"EUR", "€"},
		{"GBP", "£"},
		{"JPY", "¥"},
		{"UNKNOWN", "$"},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			if got := renderCurrencyLogo(tt.code); got != tt.expected {
				t.Errorf("renderCurrencyLogo(%q) = %q, want %q", tt.code, got, tt.expected)
			}
		})
	}
}

func TestStringInSlice(t *testing.T) {
	values := []string{"admin", "analyst", "user"}

	if !stringinSlice(values, "admin") {
		t.Error("stringinSlice() should return true for an existing value")
	}

	if stringinSlice(values, "guest") {
		t.Error("stringinSlice() should return false for a missing value")
	}
}
