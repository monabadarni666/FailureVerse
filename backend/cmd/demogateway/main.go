package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

const maxRequest = 256 << 10

var readAPI = regexp.MustCompile(`^/api/v1/(projects(/[1-9][0-9]*(/services)?)?|scenarios(/[1-9][0-9]*)?|simulations(/[1-9][0-9]*(/(metrics|events|result))?)?|intelligence/[1-9][0-9]*)$`)
var writeAPI = regexp.MustCompile(`^/api/v1/(projects|scenarios|simulations|intelligence/(lab|[1-9][0-9]*/evaluate))$`)

type gate struct {
	origin, root, user, password string
	proxy                        http.Handler
	mu                           sync.Mutex
	window                       time.Time
	reads, writes, totalWrites   int
	slots                        chan struct{}
}

func newGate(origin, root, user, password string, upstream *url.URL) *gate {
	p := httputil.NewSingleHostReverseProxy(upstream)
	p.Transport = &http.Transport{Proxy: nil, ResponseHeaderTimeout: 55 * time.Second, MaxConnsPerHost: 8, MaxIdleConnsPerHost: 4}
	p.Rewrite = func(r *httputil.ProxyRequest) {
		r.SetURL(upstream)
		r.Out.Header.Del("Authorization")
		r.Out.Header.Del("Cookie")
		r.Out.Header.Del("X-FV-Bridge-Token")
		r.Out.Header.Del("X-FailureVerse-Local")
	}
	p.Director = nil
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) { problem(w, 502, "API unavailable") }
	return &gate{origin: origin, root: root, user: user, password: password, proxy: p, slots: make(chan struct{}, 4)}
}
func problem(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
func equal(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}
func (g *gate) budget(write bool) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if now.Sub(g.window) >= time.Minute {
		g.window = now
		g.reads = 0
		g.writes = 0
	}
	if write {
		if g.writes >= 24 || g.totalWrites >= 500 {
			return false
		}
		g.writes++
		g.totalWrites++
		return true
	}
	if g.reads >= 300 {
		return false
	}
	g.reads++
	return true
}
func (g *gate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	if strings.HasPrefix(g.origin, "https://") {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	}
	if !g.budget(false) {
		w.Header().Set("Retry-After", "60")
		problem(w, 429, "Demo request limit reached")
		return
	}
	u, p, ok := r.BasicAuth()
	if !ok || !equal(u, g.user) || !equal(p, g.password) {
		w.Header().Set("WWW-Authenticate", `Basic realm="FailureVerse demo", charset="UTF-8"`)
		problem(w, 401, "Demo credentials required")
		return
	}
	if r.URL.RawPath != "" || strings.Contains(r.URL.Path, "\\") || path.Clean(r.URL.Path) != r.URL.Path {
		problem(w, 400, "Invalid path")
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/health" {
		read := r.Method == http.MethodGet && (r.URL.Path == "/health" || readAPI.MatchString(r.URL.Path))
		write := r.Method == http.MethodPost && writeAPI.MatchString(r.URL.Path)
		if !read && !write {
			problem(w, 403, "Route unavailable in the hosted demo; live experiments stay local")
			return
		}
		if len(r.URL.RawQuery) > 1024 {
			problem(w, 400, "Query too long")
			return
		}
		if write {
			if r.Header.Get("Origin") != g.origin {
				problem(w, 403, "Same-origin request required")
				return
			}
			typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || typ != "application/json" {
				problem(w, 415, "JSON required")
				return
			}
			if r.ContentLength > maxRequest {
				problem(w, 413, "Request too large")
				return
			}
			// Read and bound the entire payload before forwarding, including chunked bodies.
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequest))
			if err != nil {
				problem(w, 413, "Request too large")
				return
			}
			_ = r.Body.Close()
			r.Body = io.NopCloser(strings.NewReader(string(data)))
			r.ContentLength = int64(len(data))
			r.TransferEncoding = nil
			if !g.budget(true) {
				w.Header().Set("Retry-After", "60")
				problem(w, 429, "Demo write quota reached")
				return
			}
		}
		select {
		case g.slots <- struct{}{}:
			defer func() { <-g.slots }()
		default:
			problem(w, 429, "Demo busy; try again")
			return
		}
		g.proxy.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		problem(w, 405, "Method not allowed")
		return
	}
	f := filepath.Join(g.root, filepath.FromSlash(strings.TrimPrefix(r.URL.Path, "/")))
	if r.URL.Path == "/" {
		f = filepath.Join(g.root, "index.html")
	} else if !strings.HasPrefix(r.URL.Path, "/assets/") && r.URL.Path != "/favicon.ico" {
		problem(w, 404, "Not found")
		return
	}
	// No arbitrary filesystem reads or directory listings. The image contains only dist assets.
	info, err := os.Stat(f)
	if err != nil || !info.Mode().IsRegular() {
		problem(w, 404, "Not found")
		return
	}
	http.ServeFile(w, r, f)
}
func run() error {
	origin, user, password := os.Getenv("FV_DEMO_ORIGIN"), os.Getenv("FV_DEMO_USER"), os.Getenv("FV_DEMO_PASSWORD")
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil || !(u.Scheme == "https" || origin == "http://127.0.0.1:8180") || len(user) < 1 || strings.Contains(user, ":") || len(password) < 24 {
		return errors.New("invalid demo origin or credentials")
	}
	upstream, _ := url.Parse("http://backend:8081")
	g := newGate(origin, "/srv/web", user, password, upstream)
	srv := &http.Server{Addr: ":8080", Handler: g, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 65 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	err = srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
