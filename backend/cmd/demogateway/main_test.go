package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (*gate, *int) {
	t.Helper()
	root := t.TempDir()
	if e := os.WriteFile(filepath.Join(root, "index.html"), []byte("FailureVerse"), 0600); e != nil {
		t.Fatal(e)
	}
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-FV-Bridge-Token") != "" {
			t.Error("credential forwarded")
		}
		w.WriteHeader(200)
	}))
	t.Cleanup(s.Close)
	u, _ := url.Parse(s.URL)
	return newGate("http://127.0.0.1:8180", root, "demo", "password", u), &n
}
func hit(g *gate, method, p, body, origin string, auth bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, p, strings.NewReader(body))
	if auth {
		r.SetBasicAuth("demo", "password")
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", origin)
	r.Header.Set("X-FV-Bridge-Token", "private")
	w := httptest.NewRecorder()
	g.ServeHTTP(w, r)
	return w
}
func TestAuthenticationAndHeaders(t *testing.T) {
	g, n := fixture(t)
	w := hit(g, "GET", "/", "", "", false)
	if w.Code != 401 || w.Header().Get("WWW-Authenticate") == "" {
		t.Fatal(w.Code)
	}
	w = hit(g, "GET", "/", "", "", true)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "FailureVerse") || w.Header().Get("Content-Security-Policy") == "" || *n != 0 {
		t.Fatal(w.Code)
	}
}
func TestDenyLabAndUnknown(t *testing.T) {
	g, n := fixture(t)
	for _, p := range []string{"/api/v1/lab/run", "/api/v1/lab/history", "/api/v1/unknown", "/api/v1/projects/1/delete"} {
		if w := hit(g, "GET", p, "", "", true); w.Code != 403 {
			t.Fatal(p, w.Code)
		}
	}
	if *n != 0 {
		t.Fatal(*n)
	}
}
func TestAllowedAndOrigin(t *testing.T) {
	g, n := fixture(t)
	if w := hit(g, "GET", "/api/v1/simulations/1/metrics", "", "", true); w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, origin := range []string{"", "https://evil.example"} {
		if w := hit(g, "POST", "/api/v1/projects", "{}", origin, true); w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
	if w := hit(g, "POST", "/api/v1/projects", "{}", g.origin, true); w.Code != 200 || *n != 2 {
		t.Fatal(w.Code, *n)
	}
}
func TestBodyAndRate(t *testing.T) {
	g, n := fixture(t)
	if w := hit(g, "POST", "/api/v1/projects", strings.Repeat("x", maxRequest+1), g.origin, true); w.Code != 413 || *n != 0 {
		t.Fatal(w.Code)
	}
	g.totalWrites = 500
	if w := hit(g, "POST", "/api/v1/projects", "{}", g.origin, true); w.Code != 429 {
		t.Fatal(w.Code)
	}
	g.reads = 300
	if w := hit(g, "GET", "/health", "", "", true); w.Code != 429 {
		t.Fatal(w.Code)
	}
}
func TestPathAndMethod(t *testing.T) {
	g, n := fixture(t)
	for _, p := range []string{"/api/v1/../v1/projects", "/api/v1/%70rojects", "/assets/../index.html"} {
		if w := hit(g, "GET", p, "", "", true); w.Code != 400 {
			t.Fatal(p, w.Code)
		}
	}
	if w := hit(g, "DELETE", "/api/v1/projects/1", "", "", true); w.Code != 403 || *n != 0 {
		t.Fatal(w.Code)
	}
}
