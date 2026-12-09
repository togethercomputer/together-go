package requestconfig

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type queryBody struct{}

func (queryBody) URLQuery() (url.Values, error) {
	return url.Values{"limit": []string{"1"}}, nil
}

func TestNewRequestConfig_UnparsablePathReturnsError(t *testing.T) {
	_, err := NewRequestConfig(context.Background(), http.MethodGet, "v1/deployments/%zz/logs", queryBody{}, nil)
	if err == nil {
		t.Fatal("expected error for unparsable path with query params, got nil")
	}
	if !strings.Contains(err.Error(), "invalid URL escape") {
		t.Fatalf("expected invalid URL escape error, got %v", err)
	}
}

func TestNewRequestConfig_PathEscapedIdentifierDoesNotPanic(t *testing.T) {
	path := "v1/deployments/" + url.PathEscape("%zz") + "/logs"
	cfg, err := NewRequestConfig(context.Background(), http.MethodGet, path, queryBody{}, nil)
	if err != nil {
		t.Fatalf("NewRequestConfig: %v", err)
	}
	if got := cfg.Request.URL.EscapedPath(); !strings.Contains(got, "%25zz") {
		t.Fatalf("expected escaped identifier in path, got %q", got)
	}
	if cfg.Request.URL.Query().Get("limit") != "1" {
		t.Fatalf("expected query param limit=1, got %q", cfg.Request.URL.RawQuery)
	}
}
