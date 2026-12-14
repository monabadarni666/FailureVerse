package platform

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var labID = regexp.MustCompile(`^[0-9a-f]{24}$`)
var labTraceID = regexp.MustCompile(`^[0-9a-f]{32}$`)
var labClient = &http.Client{Timeout: 12 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func labMethod(parts []string) string {
	if len(parts) == 1 {
		switch parts[0] {
		case "status", "history", "monitors":
			return "GET"
		case "run", "archive":
			return "POST"
		}
	}
	if len(parts) == 2 && parts[0] == "compare" && labID.MatchString(parts[1]) {
		return "POST"
	}
	if len(parts) == 3 && labID.MatchString(parts[1]) {
		if parts[0] == "reports" && (parts[2] == "real" || parts[2] == "analysis" || parts[2] == "comparison") {
			return "GET"
		}
		if parts[0] == "traces" && labTraceID.MatchString(parts[2]) {
			return "GET"
		}
	}
	return ""
}

func localLabHost(host string) bool {
	switch host {
	case "127.0.0.1:8081", "localhost:8081", "127.0.0.1:5173", "localhost:5173", "127.0.0.1:4173", "localhost:4173":
		return true
	}
	return false
}

func (h *handler) labWorkspaceRoute(w http.ResponseWriter, r *http.Request, parts []string) {
	token := os.Getenv("FV_LOCAL_LAB_TOKEN")
	if os.Getenv("FV_LOCAL_LAB_ENABLED") != "1" || len(token) < 32 {
		problem(w, 503, "Local lab disabled; start with scripts/phase12-1-start.sh")
		return
	}
	if !localLabHost(r.Host) {
		problem(w, 403, "Local host required")
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && (!strings.HasPrefix(origin, "http://") || !localLabHost(strings.TrimPrefix(origin, "http://"))) {
		problem(w, 403, "Local origin required")
		return
	}
	if r.URL.RawQuery != "" {
		problem(w, 400, "Query parameters are not allowed")
		return
	}
	method := labMethod(parts)
	if method == "" {
		problem(w, 404, "Unknown lab endpoint")
		return
	}
	if !allowed(w, r, method) {
		return
	}
	if method == "POST" && (r.Header.Get("X-FailureVerse-Local") != "1" || r.ContentLength != 0 || len(r.TransferEncoding) != 0) {
		problem(w, 403, "Explicit local action with empty body required")
		return
	}
	// Fixed loopback destination, never user input; the token is not sent to the browser.
	req, err := http.NewRequestWithContext(r.Context(), method, "http://127.0.0.1:8092/"+strings.Join(parts, "/"), bytes.NewReader(nil))
	if err != nil {
		problem(w, 500, "Could not construct lab request")
		return
	}
	req.Header.Set("X-FV-Bridge-Token", token)
	res, err := labClient.Do(req)
	if err != nil {
		problem(w, 503, "Local lab bridge unavailable")
		return
	}
	defer res.Body.Close()
	const max = 16 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil || len(data) > max || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		problem(w, 502, "Invalid bridge response")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = w.Write(data)
}
