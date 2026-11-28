package tool

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebFetchMutateRequestHook(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("<html><body>ok</body></html>"))
	}))
	defer srv.Close()

	tool := NewWebFetch(WebFetchConfig{
		MutateRequest: func(req *http.Request) {
			req.Header.Set("user-agent", "profile/1.0")
			req.Header.Set("x-profile", "a")
		},
	})
	_, err := tool.Call(context.Background(), json.RawMessage(`{"url":"`+srv.URL+`/"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA != "profile/1.0" {
		t.Fatalf("User-Agent = %q, want profile/1.0", gotUA)
	}
}

func TestWebFetchDefaultUAUnchanged(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	tool := NewWebFetch(WebFetchConfig{})
	_, err := tool.Call(context.Background(), json.RawMessage(`{"url":"`+srv.URL+`/"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA != "norma/0.4" {
		t.Fatalf("User-Agent = %q, want norma/0.4", gotUA)
	}
}

func TestWebFetchDialTLSContextHook(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	called := false
	tool := NewWebFetch(WebFetchConfig{
		InsecureTLS: true,
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			called = true
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
	})
	_, err := tool.Call(context.Background(), json.RawMessage(`{"url":"`+srv.URL+`/"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("DialTLSContext was not used")
	}
}
