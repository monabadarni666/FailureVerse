package platform

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLabWorkspaceRouteGuards(t *testing.T) {
	id := strings.Repeat("a", 24)
	trace := strings.Repeat("b", 32)
	for _, tc := range []struct {
		parts  []string
		method string
	}{
		{[]string{"run"}, "POST"}, {[]string{"archive"}, "POST"}, {[]string{"monitors"}, "GET"},
		{[]string{"reports", id, "analysis"}, "GET"}, {[]string{"traces", id, trace}, "GET"},
		{[]string{"compare", id}, "POST"}, {[]string{"reports", "..", "analysis"}, ""},
		{[]string{"reports", id, "../../.env"}, ""}, {[]string{"run", "anything"}, ""},
	} {
		if got := labMethod(tc.parts); got != tc.method {
			t.Fatalf("%v: %q", tc.parts, got)
		}
	}
	h := &handler{}
	t.Setenv("FV_LOCAL_LAB_ENABLED", "0")
	r := httptest.NewRequest("GET", "http://127.0.0.1:8081/api/v1/lab/status", nil)
	w := httptest.NewRecorder()
	h.labWorkspaceRoute(w, r, []string{"status"})
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
	t.Setenv("FV_LOCAL_LAB_ENABLED", "1")
	t.Setenv("FV_LOCAL_LAB_TOKEN", strings.Repeat("x", 32))
	for _, tc := range []struct {
		method, url, origin, header string
		parts                       []string
		code                        int
	}{
		{"POST", "http://127.0.0.1:8081/api/v1/lab/run", "", "", []string{"run"}, 403},
		{"POST", "http://127.0.0.1:8081/api/v1/lab/run", "https://example.org", "1", []string{"run"}, 403},
		{"GET", "http://example.org/api/v1/lab/status", "", "", []string{"status"}, 403},
		{"GET", "http://127.0.0.1:8081/api/v1/lab/run", "", "", []string{"run"}, 405},
		{"GET", "http://127.0.0.1:8081/api/v1/lab/status?url=evil", "", "", []string{"status"}, 400},
	} {
		r := httptest.NewRequest(tc.method, tc.url, nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-FailureVerse-Local", tc.header)
		w := httptest.NewRecorder()
		h.labWorkspaceRoute(w, r, tc.parts)
		if w.Code != tc.code {
			t.Fatalf("%s %s: %d want %d", tc.method, tc.url, w.Code, tc.code)
		}
	}
}

func TestLabWorkspaceProxyFixedDestination(t *testing.T) {
	t.Setenv("FV_LOCAL_LAB_ENABLED", "1")
	t.Setenv("FV_LOCAL_LAB_TOKEN", strings.Repeat("t", 40))
	original := labClient
	defer func() { labClient = original }()
	labClient = &http.Client{Transport: labRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "http://127.0.0.1:8092/run" || r.Method != "POST" || r.Header.Get("X-FV-Bridge-Token") != strings.Repeat("t", 40) {
			t.Fatalf("wrong bridge request: %s %s", r.Method, r.URL)
		}
		return &http.Response{StatusCode: 202, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"state":"running"}`))}, nil
	})}
	r := httptest.NewRequest("POST", "http://127.0.0.1:5173/api/v1/lab/run", nil)
	r.Header.Set("X-FailureVerse-Local", "1")
	w := httptest.NewRecorder()
	(&handler{}).labWorkspaceRoute(w, r, []string{"run"})
	if w.Code != 202 || w.Body.String() != `{"state":"running"}` {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}

type labRoundTrip func(*http.Request) (*http.Response, error)

func (f labRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
