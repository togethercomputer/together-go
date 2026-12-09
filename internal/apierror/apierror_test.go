package apierror

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestErrorDumpRequest_RedactsAuthorizationHeader(t *testing.T) {
	const apiKey = "secret-together-api-key-AbCdEfGh1234"

	req, err := http.NewRequest("GET", "https://api.together.xyz/v1/models", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("api-key", apiKey)
	req.Header.Set("X-Stainless-Lang", "go")

	apierr := &Error{Request: req}
	out := string(apierr.DumpRequest(true))

	if strings.Contains(out, apiKey) {
		t.Fatalf("DumpRequest leaked the API key in the dump output:\n%s", out)
	}
	if !strings.Contains(out, "Authorization: ***") {
		t.Fatalf("expected Authorization header redacted to ***, got:\n%s", out)
	}
	if !strings.Contains(out, "Api-Key: ***") {
		t.Fatalf("expected Api-Key header redacted to ***, got:\n%s", out)
	}
	if !strings.Contains(out, "X-Stainless-Lang: go") {
		t.Fatalf("expected X-Stainless-Lang header to pass through, got:\n%s", out)
	}
}

func TestErrorDumpRequest_DoesNotMutateLiveRequestHeaders(t *testing.T) {
	const apiKey = "secret-leave-me-alone"

	req, err := http.NewRequest("GET", "https://api.together.xyz/v1/models", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

	apierr := &Error{Request: req}
	_ = apierr.DumpRequest(true)

	if got := req.Header.Get("Authorization"); got != "Bearer "+apiKey {
		t.Fatalf("DumpRequest mutated the live request header: got %q, want %q",
			got, "Bearer "+apiKey)
	}
}

func TestErrorDumpResponse_RedactsSetCookie(t *testing.T) {
	const cookie = "_SESSION=4hl5Nz9ATGm8CVMkQ7c; HttpOnly; Secure; SameSite=Strict"

	resp := &http.Response{
		StatusCode: http.StatusBadRequest,
		ProtoMajor: 1, ProtoMinor: 1,
		Header:     http.Header{},
		Body:       io.NopCloser(bytes.NewReader(nil)),
	}
	resp.Header.Set("Set-Cookie", cookie)
	resp.Header.Set("X-Request-Id", "req_abc123")

	apierr := &Error{Response: resp}
	out := string(apierr.DumpResponse(true))

	if strings.Contains(out, cookie) {
		t.Fatalf("DumpResponse leaked the Set-Cookie value:\n%s", out)
	}
	if !strings.Contains(out, "Set-Cookie: ***") {
		t.Fatalf("expected Set-Cookie header redacted to ***, got:\n%s", out)
	}
	if !strings.Contains(out, "X-Request-Id: req_abc123") {
		t.Fatalf("expected X-Request-Id to pass through, got:\n%s", out)
	}
}

func TestRedactHeaders_NoAllocationWhenNothingToRedact(t *testing.T) {
	headers := http.Header{}
	headers.Set("X-Stainless-Lang", "go")
	headers.Set("Content-Type", "application/json")

	got := redactHeaders(headers)
	if got.Get("X-Stainless-Lang") != "go" {
		t.Fatalf("non-sensitive header altered")
	}
	if got.Get("Content-Type") != "application/json" {
		t.Fatalf("non-sensitive header altered")
	}
}
