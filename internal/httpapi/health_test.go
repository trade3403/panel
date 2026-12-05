package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(method, path string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.Host = "127.0.0.1:17800"
	return r
}

func TestHealthOnly(t *testing.T) {
	cases := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/healthz", http.StatusOK},
		{http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
		{http.MethodHead, "/healthz", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/healthz", http.StatusMethodNotAllowed},
		{http.MethodGet, "/", http.StatusNotFound},
		{http.MethodGet, "/api/v1/sites", http.StatusNotFound},
		{http.MethodGet, "/healthz/", http.StatusNotFound},
		{http.MethodGet, "/%68ealthz", http.StatusNotFound},
		{http.MethodGet, "/healthz?x=1", http.StatusBadRequest},
		{http.MethodGet, "/healthz?", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			Handler().ServeHTTP(w, request(tc.method, tc.path))
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
			if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" {
				t.Fatal("missing security headers")
			}
			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("unexpected CORS permission")
			}
			if tc.want == http.StatusOK {
				if w.Body.String() != "{\"status\":\"ok\"}\n" || w.Header().Get("Content-Type") != "application/json" {
					t.Fatal("unexpected health response")
				}
			}
		})
	}
}

func TestDevelopmentBoundary(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*http.Request)
		want   int
	}{
		{"preview", func(r *http.Request) {
			r.Host = "127.0.0.1:4173"
			r.Header.Set("Sec-Fetch-Site", "same-origin")
		}, 200},
		{"dev", func(r *http.Request) {
			r.Host = "127.0.0.1:5173"
			r.Header.Set("Origin", "http://"+r.Host)
		}, 200},
		{"unknown host", func(r *http.Request) { r.Host = "external.example" }, 403},
		{"empty host", func(r *http.Request) { r.Host = "" }, 403},
		{"unknown port", func(r *http.Request) { r.Host = "127.0.0.1:80" }, 403},
		{"forwarded spoof", func(r *http.Request) {
			r.Host = "external.example"
			r.Header.Set("X-Forwarded-Host", "127.0.0.1:17800")
			r.Header.Set("Forwarded", "host=127.0.0.1:17800")
		}, 403},
		{"cross origin", func(r *http.Request) { r.Header.Set("Origin", "https://external.example") }, 403},
		{"different port origin", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:4173") }, 403},
		{"null origin", func(r *http.Request) { r.Header.Set("Origin", "null") }, 403},
		{"duplicate origin", func(r *http.Request) {
			r.Header.Add("Origin", "http://"+r.Host)
			r.Header.Add("Origin", "http://"+r.Host)
		}, 403},
		{"cross site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
		{"same site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }, 403},
		{"body", func(r *http.Request) { r.ContentLength = 1 }, 400},
		{"unknown body size", func(r *http.Request) { r.ContentLength = -1 }, 400},
		{"chunked", func(r *http.Request) { r.TransferEncoding = []string{"chunked"} }, 400},
		{"absolute target", func(r *http.Request) {
			r.URL.Scheme = "http"
			r.URL.Host = r.Host
		}, 404},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := request(http.MethodGet, "/healthz")
			tc.mutate(r)
			w := httptest.NewRecorder()
			Handler().ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func FuzzHealthBoundary(f *testing.F) {
	f.Add("127.0.0.1:17800", "GET", "/healthz", "")
	f.Add("external.example", "GET", "/healthz", "")
	f.Add("127.0.0.1:4173", "POST", "/healthz", "")
	f.Add("127.0.0.1:5173", "GET", "/healthz", "x=1")
	f.Fuzz(func(t *testing.T, host, method, path, query string) {
		if len(host)+len(method)+len(path)+len(query) > 8192 {
			t.Skip()
		}
		r := request(http.MethodGet, "/healthz")
		r.Host, r.Method, r.URL.Path, r.URL.RawQuery = host, method, path, query
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, r)
		wantSuccess := (host == "127.0.0.1:17800" || host == "127.0.0.1:4173" || host == "127.0.0.1:5173") && method == http.MethodGet && path == "/healthz" && query == ""
		if (w.Code == http.StatusOK) != wantSuccess {
			t.Fatalf("unexpected response status %d", w.Code)
		}
		if !wantSuccess && strings.Contains(w.Body.String(), "\"status\":\"ok\"") {
			t.Fatal("success payload on rejected request")
		}
	})
}
