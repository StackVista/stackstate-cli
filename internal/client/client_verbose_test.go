package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stackvista/stackstate-cli/internal/printer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerboseApiClientsUseRedactingTransportAndKeepTlsConfig(t *testing.T) {
	pr := printer.NewMockPrinter(nil)

	api, _, err := NewApiClient(context.Background(), true, &pr, "ua", "https://x/api", "tok", "", "", true, nil)
	require.Nil(t, err)
	admin, _, err := NewAdminApiClient(context.Background(), true, &pr, "ua", "https://x/admin", "tok", "", "", true, nil)
	require.Nil(t, err)

	for name, cfg := range map[string]struct {
		debug  bool
		client *http.Client
	}{
		"api":   {api.GetConfig().Debug, api.GetConfig().HTTPClient},
		"admin": {admin.GetConfig().Debug, admin.GetConfig().HTTPClient},
	} {
		assert.False(t, cfg.debug, "%s: the generated dump prints credentials and must stay disabled", name)
		dt, ok := cfg.client.Transport.(*redactingDebugTransport)
		require.True(t, ok, name)
		base, ok := dt.base.(*http.Transport)
		require.True(t, ok, name)
		assert.True(t, base.TLSClientConfig.InsecureSkipVerify, "%s: the skip-ssl transport must be kept", name)
	}
}

func TestNonVerboseApiClientHasNoDebugTransport(t *testing.T) {
	pr := printer.NewMockPrinter(nil)

	api, _, err := NewApiClient(context.Background(), false, &pr, "ua", "https://x/api", "tok", "", "", false, nil)
	require.Nil(t, err)

	assert.False(t, api.GetConfig().Debug)
	if c := api.GetConfig().HTTPClient; c != nil {
		_, isDebug := c.Transport.(*redactingDebugTransport)
		assert.False(t, isDebug)
	}
}

func TestVerboseGeneratedApiCallDoesNotLogCredentials(t *testing.T) {
	var receivedHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedHeaders = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":{"major":7,"minor":0,"patch":0,"diff":""},"deploymentMode":"SelfHosted"}`))
	}))
	defer server.Close()

	for name, tokens := range map[string][3]string{
		"api token":                        {"api-secret", "", ""},
		"service token":                    {"", "svctok-secret", ""},
		"kubernetes service account token": {"", "", "k8s-secret"},
	} {
		t.Run(name, func(t *testing.T) {
			logs := captureStdLog(t)
			pr := printer.NewMockPrinter(nil)
			c, ctx, err := NewStackStateClient(context.Background(), true, &pr, "test", server.URL, "/api", "/admin",
				tokens[0], tokens[1], tokens[2], false, nil)
			require.Nil(t, err)

			_, _, connectErr := c.Connect()
			require.Nil(t, connectErr)
			require.NotNil(t, ctx)

			secret := tokens[0] + tokens[1] + tokens[2]
			assert.True(t, headerContains(receivedHeaders, secret), "the token must still be sent")
			assert.NotContains(t, logs.String(), secret)
			assert.Contains(t, logs.String(), "REDACTED")
			assert.Contains(t, logs.String(), "GET /api/server/info")
		})
	}
}

func headerContains(h http.Header, value string) bool {
	for _, values := range h {
		for _, v := range values {
			if v == value {
				return true
			}
		}
	}
	return false
}
