package client

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"net/http/httputil"
	"strings"

	"github.com/stackvista/stackstate-cli/internal/redact"
)

// sensitiveHeaderParts cover the CLI's credential headers (X-API-Token, X-API-Key, X-API-ServiceBearer) and
// standard ones (Authorization, Proxy-Authorization, Cookie, Set-Cookie), and redact new ones by default.
// Header names are canonicalised by net/http ("X-Api-Servicebearer"), so they are matched as substrings.
var sensitiveHeaderParts = []string{"token", "key", "bearer", "auth", "secret", "password", "cookie", "credential"}

func isSensitiveHeader(name string) bool {
	lower := strings.ToLower(name)
	for _, part := range sensitiveHeaderParts {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return false
}

// redactingDebugTransport replaces the request/response dump of the generated API clients, which prints credential
// headers. It produces a similar dump with credential headers and JSON body fields redacted.
type redactingDebugTransport struct {
	base http.RoundTripper
}

// withRedactingDebugTransport returns a copy of the client whose transport dumps redacted requests and responses.
// http.DefaultClient is never modified.
func withRedactingDebugTransport(c *http.Client) *http.Client {
	var wrapped http.Client
	if c != nil {
		wrapped = *c
	}
	base := wrapped.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	wrapped.Transport = &redactingDebugTransport{base: base}
	return &wrapped
}

func (t *redactingDebugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.dumpRequest(req)

	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	t.dumpResponse(resp)
	return resp, nil
}

func (t *redactingDebugTransport) dumpRequest(req *http.Request) {
	// Dump a clone so the request that is sent is not modified, as required by the RoundTripper contract.
	// With body=false, DumpRequestOut does not read the body that still has to be sent.
	clone := req.Clone(req.Context())
	clone.Header = redactHeaders(req.Header)
	head, err := httputil.DumpRequestOut(clone, false)
	if err != nil {
		log.Printf("\ncould not dump request: %v\n", err)
		return
	}

	// The body is only dumped when it can be read again via GetBody.
	var body []byte
	if req.Body != nil && req.Body != http.NoBody && req.GetBody != nil {
		if rc, err := req.GetBody(); err == nil {
			body, _ = io.ReadAll(rc)
			rc.Close() //nolint:errcheck
		}
	}
	log.Printf("\n%s%s\n", head, redactBody(body, req.Header.Get("Content-Type"), redact.IsSensitiveRequestName))
}

func (t *redactingDebugTransport) dumpResponse(resp *http.Response) {
	headers := resp.Header
	resp.Header = redactHeaders(headers)
	head, err := httputil.DumpResponse(resp, false)
	resp.Header = headers
	if err != nil {
		log.Printf("\ncould not dump response: %v\n", err)
		return
	}

	var body []byte
	if resp.Body != nil && resp.Body != http.NoBody {
		var readErr error
		body, readErr = io.ReadAll(resp.Body)
		resp.Body.Close() //nolint:errcheck
		// Hand the buffered body back to the caller; a read error is passed on after the data that was read.
		var rest io.Reader = bytes.NewReader(body)
		if readErr != nil {
			rest = io.MultiReader(rest, errReader{readErr})
		}
		resp.Body = io.NopCloser(rest)
	}
	log.Printf("\n%s%s\n", head, redactBody(body, headers.Get("Content-Type"), redact.IsSensitiveName))
}

func redactHeaders(headers http.Header) http.Header {
	redacted := headers.Clone()
	for name, values := range redacted {
		if !isSensitiveHeader(name) {
			continue
		}
		for i := range values {
			values[i] = redact.Value
		}
	}
	return redacted
}

// redactBody redacts credential fields in JSON bodies. Other bodies are returned unchanged.
func redactBody(body []byte, contentType string, sensitive func(string) bool) []byte {
	if len(body) == 0 {
		return body
	}
	mediaType, _, _ := mime.ParseMediaType(contentType)
	if mediaType != "application/json" && !strings.HasSuffix(mediaType, "+json") {
		return body
	}
	// UseNumber keeps large IDs exact; the dump should show the body as the server sent it, apart from redaction.
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var doc interface{}
	if err := dec.Decode(&doc); err != nil {
		return body
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(redactJSON(doc, sensitive)); err != nil {
		return body
	}
	return bytes.TrimRight(out.Bytes(), "\n")
}

func redactJSON(v interface{}, sensitive func(string) bool) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		for k, child := range val {
			if sensitive(k) {
				val[k] = redactAll(child)
			} else {
				val[k] = redactJSON(child, sensitive)
			}
		}
		return val
	case []interface{}:
		for i, child := range val {
			val[i] = redactJSON(child, sensitive)
		}
		return val
	default:
		return v
	}
}

// redactAll replaces every string and number below a sensitive field, e.g. a list of tokens.
func redactAll(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		for k, child := range val {
			val[k] = redactAll(child)
		}
		return val
	case []interface{}:
		for i, child := range val {
			val[i] = redactAll(child)
		}
		return val
	case string, json.Number:
		return redact.Value
	default:
		return v
	}
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }
