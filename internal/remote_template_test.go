package internal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestRemoteTemplateRetriesAfterFailure(t *testing.T) {
	var templateCalls atomic.Int32
	var schemaCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/template":
			if templateCalls.Add(1) == 1 {
				http.Error(w, "temporary failure", http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte("template-content"))
		case "/schema":
			if schemaCalls.Add(1) == 1 {
				http.Error(w, "temporary failure", http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`{"type":"object"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rt := NewRemoteTemplate(srv.URL+"/template", srv.URL+"/schema")
	ctx := context.Background()

	if _, err := rt.Template(ctx); err == nil {
		t.Fatal("expected first Template() call to fail")
	}
	got, err := rt.Template(ctx)
	if err != nil {
		t.Fatalf("expected retry Template() call to succeed, got error: %v", err)
	}
	if got != "template-content" {
		t.Fatalf("expected template-content, got %q", got)
	}
	if _, err := rt.Template(ctx); err != nil {
		t.Fatalf("expected cached Template() call to succeed, got error: %v", err)
	}
	if templateCalls.Load() != 2 {
		t.Fatalf("expected 2 template HTTP calls (1 failure + 1 cached success), got %d", templateCalls.Load())
	}

	if _, err := rt.Schema(ctx); err == nil {
		t.Fatal("expected first Schema() call to fail")
	}
	schema, err := rt.Schema(ctx)
	if err != nil {
		t.Fatalf("expected retry Schema() call to succeed, got error: %v", err)
	}
	if schema == nil {
		t.Fatal("expected non-nil schema after retry")
	}
	if _, err := rt.Schema(ctx); err != nil {
		t.Fatalf("expected cached Schema() call to succeed, got error: %v", err)
	}
	if schemaCalls.Load() != 2 {
		t.Fatalf("expected 2 schema HTTP calls (1 failure + 1 cached success), got %d", schemaCalls.Load())
	}
}
