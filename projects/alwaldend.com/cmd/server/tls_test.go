package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProductionRedirects(t *testing.T) {
	const domain = "example.com"
	const path = "/docs/a%2Fb/?q=two%20words&n=2"
	site := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	secure := redirectSiteAlias(domain, "www.example.com", site)
	for _, test := range []struct {
		base    string
		handler http.Handler
		status  int
	}{
		{"http://example.com", redirectHTTPS(domain), 301},
		{"http://other.example.com", redirectHTTPS(domain), 301},
		{"https://WWW.example.com:443", secure, 301},
		{"https://example.com", secure, 200},
	} {
		t.Run(test.base, func(t *testing.T) {
			response := httptest.NewRecorder()
			test.handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.base+path, nil))
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
			if test.status == 301 && response.Header().Get("Location") != "https://example.com"+path {
				t.Errorf("unexpected redirect %q", response.Header().Get("Location"))
			}
		})
	}
}
