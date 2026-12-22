package client

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stackvista/stackstate-cli/internal/redact"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func captureStdLog(t *testing.T) *bytes.Buffer {
	var buf bytes.Buffer
	prevOut, prevFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	})
	return &buf
}

type received struct {
	header http.Header
	body   string
}

func newTestServer(t *testing.T, contentType, responseBody string) (*httptest.Server, *received) {
	rec := &received{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.header = r.Header.Clone()
		b, _ := io.ReadAll(r.Body)
		rec.body = string(b)
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "session-secret"})
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write([]byte(responseBody))
	}))
	t.Cleanup(server.Close)
	return server, rec
}

func doRequest(t *testing.T, req *http.Request) string {
	resp, err := withRedactingDebugTransport(nil).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(body)
}

// The generated clients send these headers (see localVarHeaderParams in generated/*/api_*.go).
func setCLIAuthHeaders(req *http.Request) {
	req.Header.Set("X-API-Token", "api-secret")
	req.Header.Set("X-API-Key", "svctok-secret")
	req.Header.Set("X-API-ServiceBearer", "k8s-secret")
}

func TestRedactingDebugTransportRedactsCredentialHeadersButSendsThem(t *testing.T) {
	server, rec := newTestServer(t, "application/json", `{"ok":true}`)
	logs := captureStdLog(t)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, strings.NewReader(`{"name":"monitor"}`))
	require.NoError(t, err)
	setCLIAuthHeaders(req)
	req.Header.Set("Authorization", "ApiToken auth-secret")
	req.Header.Set("Content-Type", "application/json")

	body := doRequest(t, req)

	assert.Equal(t, "api-secret", rec.header.Get("X-API-Token"))
	assert.Equal(t, "svctok-secret", rec.header.Get("X-API-Key"))
	assert.Equal(t, "k8s-secret", rec.header.Get("X-API-ServiceBearer"))
	assert.Equal(t, `{"name":"monitor"}`, rec.body)
	assert.Equal(t, `{"ok":true}`, body, "the caller must still be able to read the response body")
	assert.Equal(t, "api-secret", req.Header.Get("X-API-Token"), "original request must not be modified")

	out := logs.String()
	for _, secret := range []string{"api-secret", "svctok-secret", "k8s-secret", "auth-secret", "session-secret"} {
		assert.NotContains(t, out, secret)
	}
	for _, header := range []string{"X-Api-Token", "X-Api-Key", "X-Api-Servicebearer", "Authorization", "Set-Cookie"} {
		assert.Contains(t, out, header+": REDACTED")
	}
	assert.Contains(t, out, "Content-Type: application/json")
	assert.Contains(t, out, `{"name":"monitor"}`)
	assert.Contains(t, out, `{"ok":true}`)
}

func TestRedactingDebugTransportRedactsTokenFieldsInJsonBodies(t *testing.T) {
	server, rec := newTestServer(t, "application/json; charset=utf-8",
		`{"name":"ci","token":"svctok-created-secret","expiration":null,"nested":[{"apiToken":"nested-secret","url":"x"}]}`)
	logs := captureStdLog(t)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, strings.NewReader(`{"password":"pw-secret","name":"ci"}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	body := doRequest(t, req)

	assert.Equal(t, `{"password":"pw-secret","name":"ci"}`, rec.body, "the real body must be sent")
	assert.Contains(t, body, "svctok-created-secret", "the caller must get the real response")
	out := logs.String()
	for _, secret := range []string{"svctok-created-secret", "nested-secret", "pw-secret"} {
		assert.NotContains(t, out, secret)
	}
	assert.Contains(t, out, `"token":"REDACTED"`)
	assert.Contains(t, out, `"name":"ci"`)
}

func TestRedactingDebugTransportLeavesNonJsonBodiesUnchanged(t *testing.T) {
	server, _ := newTestServer(t, "text/plain", "token: not-json")
	logs := captureStdLog(t)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	doRequest(t, req)

	assert.Contains(t, logs.String(), "token: not-json")
}

func TestRedactingDebugTransportSendsBodyWithoutGetBody(t *testing.T) {
	server, rec := newTestServer(t, "application/json", `{}`)
	logs := captureStdLog(t)
	// A plain io.Reader gives no GetBody, so the body can only be read once and must not be dumped.
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, io.MultiReader(strings.NewReader("streamed-body")))
	require.NoError(t, err)
	require.Nil(t, req.GetBody)

	doRequest(t, req)

	assert.Equal(t, "streamed-body", rec.body)
	assert.NotContains(t, logs.String(), "streamed-body")
}

func TestIsSensitiveHeader(t *testing.T) {
	for _, name := range []string{"X-API-Token", "X-API-Key", "X-API-ServiceBearer", "Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie"} {
		assert.True(t, isSensitiveHeader(name), name)
		assert.True(t, isSensitiveHeader(http.CanonicalHeaderKey(name)), "canonical form of "+name)
	}
	for _, name := range []string{"Content-Type", "Accept", "User-Agent", "Content-Length"} {
		assert.False(t, isSensitiveHeader(name), name)
	}
}

func TestRedactBody(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected string
	}{
		{"strings in array under sensitive key", `{"tokens":["a-secret","b-secret"]}`, `{"tokens":["REDACTED","REDACTED"]}`},
		{"nested object under sensitive key", `{"credentials":{"user":"u","pw":"p"}}`, `{"credentials":{"pw":"REDACTED","user":"REDACTED"}}`},
		{"unrelated fields kept", `{"author":"jane","key":"topic-key"}`, `{"author":"jane","key":"topic-key"}`},
		{"large numbers kept exact", `{"id":123456789012345678}`, `{"id":123456789012345678}`},
		{"html characters not escaped", `{"query":"a < b && c > d"}`, `{"query":"a < b && c > d"}`},
		{"top-level array", `[{"token":"t"}]`, `[{"token":"REDACTED"}]`},
		{"invalid json unchanged", `{"token":`, `{"token":`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(redactBody([]byte(tt.body), "application/json", redact.IsSensitiveName)))
		})
	}
}

type failingBody struct {
	data []byte
	err  error
}

func (b *failingBody) Read(p []byte) (int, error) {
	if len(b.data) == 0 {
		return 0, b.err
	}
	n := copy(p, b.data)
	b.data = b.data[n:]
	return n, nil
}

func (b *failingBody) Close() error { return nil }

type staticRoundTripper struct{ resp *http.Response }

func (s staticRoundTripper) RoundTrip(*http.Request) (*http.Response, error) { return s.resp, nil }

func TestRedactingDebugTransportPassesOnBodyReadErrors(t *testing.T) {
	captureStdLog(t)
	readErr := io.ErrUnexpectedEOF
	resp := &http.Response{StatusCode: 200, Header: http.Header{}, Body: &failingBody{data: []byte("partial"), err: readErr}}
	transport := &redactingDebugTransport{base: staticRoundTripper{resp}}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.invalid", nil)
	require.NoError(t, err)

	got, err := transport.RoundTrip(req)
	require.NoError(t, err)
	body, err := io.ReadAll(got.Body)

	assert.Equal(t, "partial", string(body))
	assert.ErrorIs(t, err, readErr, "the caller must see the read error, as without the debug transport")
}

func TestWithRedactingDebugTransportDoesNotModifyDefaultClient(t *testing.T) {
	before := http.DefaultClient.Transport

	c := withRedactingDebugTransport(http.DefaultClient)

	assert.Equal(t, before, http.DefaultClient.Transport)
	assert.IsType(t, &redactingDebugTransport{}, c.Transport)
}

func TestWithRedactingDebugTransportWrapsExistingTransport(t *testing.T) {
	base := &http.Transport{}

	c := withRedactingDebugTransport(&http.Client{Transport: base})

	dt, ok := c.Transport.(*redactingDebugTransport)
	require.True(t, ok)
	assert.Same(t, base, dt.base)
}

func TestRedactBodyRequestRedactsBareKey(t *testing.T) {
	// `sts license update --key` sends {"key": "<license key>"}.
	assert.Equal(t, `{"key":"REDACTED"}`, string(redactBody([]byte(`{"key":"LICENSE-SECRET"}`), "application/json", redact.IsSensitiveRequestName)))
	assert.Equal(t, `{"key":"topic-key"}`, string(redactBody([]byte(`{"key":"topic-key"}`), "application/json", redact.IsSensitiveName)),
		"responses keep non-secret key fields, e.g. of topic messages")
}
