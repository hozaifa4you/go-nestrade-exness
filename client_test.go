package exness

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDoJSONRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/api/orders" {
			t.Errorf("path = %q, want /api/orders", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}

		var request map[string]string
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if request["symbol"] != "EURUSD" {
			t.Errorf("symbol = %q, want EURUSD", request["symbol"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"order-1"}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", nil)
	if err != nil {
		t.Fatal(err)
	}

	var response struct {
		ID string `json:"id"`
	}
	err = client.Do(context.Background(), http.MethodPost, "orders", map[string]string{"symbol": "EURUSD"}, &response)
	if err != nil {
		t.Fatal(err)
	}
	if response.ID != "order-1" {
		t.Errorf("response ID = %q, want order-1", response.ID)
	}
}

func TestDoReturnsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not authorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = client.Do(context.Background(), http.MethodGet, "account", nil, nil)
	httpErr, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("error = %T, want *HTTPError", err)
	}
	if httpErr.StatusCode != http.StatusUnauthorized || !strings.Contains(httpErr.Body, "not authorized") {
		t.Errorf("HTTPError = %#v, want status 401 and response body", httpErr)
	}
}

func TestNewClientRejectsInvalidBaseURL(t *testing.T) {
	for _, baseURL := range []string{"", "ftp://example.com", "******example.com", "https://example.com?token=x"} {
		if _, err := NewClient(baseURL, nil); err == nil {
			t.Errorf("NewClient(%q) succeeded, want error", baseURL)
		}
	}
}

func TestDoRejectsUnsafeEndpoint(t *testing.T) {
	client, err := NewClient("https://example.com/api", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"/orders", "../orders", "https://other.example/orders"} {
		if err := client.Do(context.Background(), http.MethodGet, endpoint, nil, nil); err == nil {
			t.Errorf("Do(..., %q, ...) succeeded, want error", endpoint)
		}
	}
}
