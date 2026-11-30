package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T, maxSize int) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(newIdenticonHandler(maxSize))
	t.Cleanup(server.Close)
	return server
}

func get(t *testing.T, url string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return response, body
}

func TestIdenticonEndpointReturnsPNG(t *testing.T) {
	server := newTestServer(t, 256)
	response, body := get(t, server.URL+"/v1/identicon/hello.png?size=64&style=mosaic", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type = %q, want image/png", got)
	}
	if got := response.Header.Get("ETag"); got == "" {
		t.Fatal("etag is empty")
	}
	if got := response.Header.Get("Cache-Control"); got != "public, max-age=86400" {
		t.Fatalf("cache control = %q", got)
	}
	if len(body) < 8 || !bytes.Equal(body[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Fatalf("body is not a PNG: %x", body[:min(len(body), 8)])
	}
}

func TestIdenticonIsDeterministic(t *testing.T) {
	server := newTestServer(t, 256)
	_, first := get(t, server.URL+"/v1/identicon/stable.png?size=48&grid=6", nil)
	_, second := get(t, server.URL+"/v1/identicon/stable.png?size=48&grid=6", nil)
	if !bytes.Equal(first, second) {
		t.Fatal("two identical requests returned different bytes")
	}
}

func TestIdenticonHonoursIfNoneMatch(t *testing.T) {
	server := newTestServer(t, 256)
	response, _ := get(t, server.URL+"/v1/identicon/cached.png?size=32", nil)
	etag := response.Header.Get("ETag")
	if etag == "" {
		t.Fatal("etag is empty")
	}
	response, body := get(t, server.URL+"/v1/identicon/cached.png?size=32", map[string]string{
		"If-None-Match": etag,
	})
	if response.StatusCode != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", response.StatusCode)
	}
	if len(body) != 0 {
		t.Fatalf("304 body = %d bytes, want 0", len(body))
	}
}

func TestIdenticonRejectsInvalidParameters(t *testing.T) {
	server := newTestServer(t, 128)
	cases := []string{
		"/v1/identicon/hello.png?size=8",
		"/v1/identicon/hello.png?size=4096",
		"/v1/identicon/hello.png?grid=0",
		"/v1/identicon/hello.png?grid=100",
		"/v1/identicon/hello.png?style=unknown",
		"/v1/identicon/hello.png?gray=maybe",
		"/v1/identicon/hello.png?background=xyz",
		"/v1/identicon/hello.png?size=abc",
		"/v1/identicon/",
		"/v1/identicon/hello.gif",
	}
	for _, path := range cases {
		response, _ := get(t, server.URL+path, nil)
		if response.StatusCode != http.StatusBadRequest && response.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 400 or 404", path, response.StatusCode)
		}
	}
}

func TestHealthAndVersion(t *testing.T) {
	server := newTestServer(t, 64)
	response, body := get(t, server.URL+"/healthz", nil)
	if response.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("healthz = %d %q", response.StatusCode, body)
	}
	response, body = get(t, server.URL+"/version", nil)
	if response.StatusCode != http.StatusOK || string(body) != version {
		t.Fatalf("version = %d %q, want %q", response.StatusCode, body, version)
	}
}
