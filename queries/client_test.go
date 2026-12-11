package queries

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newServer(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	old := APIURL
	APIURL = srv.URL
	t.Cleanup(func() { APIURL = old })
}

func TestRecord(t *testing.T) {
	var gotPath string
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"answer":[]}`))
	})

	b, err := Record(t.Context(), "google1", "mx", "example.com")
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if string(b) != `{"answer":[]}` {
		t.Errorf("Record() body = %q", b)
	}
	if want := "/google1/example.com/mx"; gotPath != want {
		t.Errorf("request path = %q, want %q", gotPath, want)
	}
}

func TestReversePTR(t *testing.T) {
	var gotPath string
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{}`))
	})

	if _, err := ReversePTR(t.Context(), "quad9", "2001:db8::1"); err != nil {
		t.Fatalf("ReversePTR() error = %v", err)
	}
	if want := "/quad9/x/2001:db8::1"; gotPath != want {
		t.Errorf("request path = %q, want %q", gotPath, want)
	}
}

func TestRecordEscaping(t *testing.T) {
	var gotPath string
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_, _ = w.Write([]byte(`{}`))
	})

	if _, err := Record(t.Context(), "google1", "a", "a%b"); err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if want := "/google1/a%25b/a"; gotPath != want {
		t.Errorf("request path = %q, want %q", gotPath, want)
	}
}

func TestRecordRejectsPathInput(t *testing.T) {
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s", r.URL.Path)
	})

	for _, tc := range []struct{ resolver, domain string }{
		{"google1", "foo/../bar"},
		{"google1", ".."},
		{"google1", "."},
		{"google1", ""},
		{"../quad9", "example.com"},
	} {
		if _, err := Record(t.Context(), tc.resolver, "a", tc.domain); err == nil {
			t.Errorf("Record(%q, %q) error = nil, want error", tc.resolver, tc.domain)
		}
	}
}

func TestRecordErrors(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantAPI  bool
		wantBody bool
	}{
		{name: "json error body", status: http.StatusInternalServerError, body: `{"code":503,"message":"NXDOMAIN"}`, wantAPI: true, wantBody: true},
		{name: "html error body", status: http.StatusNotFound, body: `<html>404</html>`, wantAPI: true},
		{name: "invalid json on success", status: http.StatusOK, body: `not json`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})

			_, err := Record(t.Context(), "google1", "a", "example.com")
			if err == nil {
				t.Fatal("Record() error = nil, want error")
			}
			apiErr, ok := errors.AsType[*APIError](err)
			if ok != tt.wantAPI {
				t.Fatalf("errors.AsType[*APIError] ok = %v, want %v (err = %v)", ok, tt.wantAPI, err)
			}
			if ok && (apiErr.Body != nil) != tt.wantBody {
				t.Errorf("APIError.Body = %q, wantBody %v", apiErr.Body, tt.wantBody)
			}
		})
	}
}
