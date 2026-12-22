package redact

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsSensitiveName(t *testing.T) {
	for _, name := range []string{
		"token", "apiToken", "api-token", "service_token", "tokens", "refreshtoken",
		"password", "db_pass", "pwd", "passphrase", "clientSecret", "credentials", "bearer", "jwt", "auth", "authorization", "oAuth",
		"apiKey", "apikey", "APIKEY", "API_KEY", "apiKeys", "privateKey", "privatekey", "private_key", "accessKey", "accesskey",
		"licenseKey", "sshKey", "integrationKey", "secretkey",
	} {
		assert.True(t, IsSensitiveName(name), name)
	}
	for _, name := range []string{"author", "monkey", "key", "keys", "sortKey", "keyword", "name", "url", "expiration", "passive", "compass"} {
		assert.False(t, IsSensitiveName(name), name)
	}
}

func TestIsSensitiveRequestName(t *testing.T) {
	for _, name := range []string{"key", "keys", "sortKey", "webhook_key", "token", "password"} {
		assert.True(t, IsSensitiveRequestName(name), name)
	}
	for _, name := range []string{"author", "name", "url", "keyword", "monkey"} {
		assert.False(t, IsSensitiveRequestName(name), name)
	}
}

func TestNameParts(t *testing.T) {
	assert.Equal(t, []string{"x", "api", "service", "bearer"}, nameParts("X-API-ServiceBearer"))
	assert.Equal(t, []string{"api", "token"}, nameParts("APIToken"))
	assert.Equal(t, []string{"client", "secret"}, nameParts("client_secret"))
}

func TestURL(t *testing.T) {
	assert.Equal(t, "https://REDACTED@example.com/api", URL("https://user:pass@example.com/api"))
	assert.Equal(t, "https://REDACTED@example.com", URL("https://token@example.com"))
	assert.Equal(t, "https://example.com/api", URL("https://example.com/api"))
	assert.Equal(t, "not a url", URL("not a url"))
	assert.Equal(t, "user@example.com", URL("user@example.com"), "values that are not URLs stay unchanged")
}
