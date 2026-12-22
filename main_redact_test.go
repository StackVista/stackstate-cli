package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactTokenArgs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected []string
	}{
		{
			name:     "separate value",
			args:     []string{"sts", "monitor", "list", "--api-token", "secret", "-v"},
			expected: []string{"sts", "monitor", "list", "--api-token", "REDACTED", "-v"},
		},
		{
			name:     "equals value",
			args:     []string{"sts", "context", "save", "--service-token=svctok-secret", "--url", "https://x"},
			expected: []string{"sts", "context", "save", "--service-token=REDACTED", "--url", "https://x"},
		},
		{
			name:     "k8s token",
			args:     []string{"sts", "--k8s-sa-token", "eyJ-secret", "monitor", "list"},
			expected: []string{"sts", "--k8s-sa-token", "REDACTED", "monitor", "list"},
		},
		{
			name:     "flag as last argument",
			args:     []string{"sts", "monitor", "list", "--api-token"},
			expected: []string{"sts", "monitor", "list", "--api-token"},
		},
		{
			name:     "license key",
			args:     []string{"sts", "license", "update", "--key", "lic-secret"},
			expected: []string{"sts", "license", "update", "--key", "REDACTED"},
		},
		{
			name:     "license key with equals",
			args:     []string{"sts", "license", "update", "--key=lic-secret"},
			expected: []string{"sts", "license", "update", "--key=REDACTED"},
		},
		{
			name: "stackpack parameters in all flag forms",
			args: []string{"sts", "stackpack", "install", "-p", "api_key=k-secret", "--parameter", "url=https://x",
				"--parameter=password=pw-secret", "-p=name=n", "-pclient_secret=cs-secret", "-p", "a=1,token=t-secret"},
			expected: []string{"sts", "stackpack", "install", "-p", "api_key=REDACTED", "--parameter", "url=https://x",
				"--parameter=password=REDACTED", "-p=name=n", "-pclient_secret=REDACTED", "-p", "a=1,token=REDACTED"},
		},
		{
			name:     "parameter shorthand combined with verbose flag",
			args:     []string{"sts", "stackpack", "install", "-vp", "api_key=k1", "-vvpapi_key=k2", "-vp=token=k3"},
			expected: []string{"sts", "stackpack", "install", "-vp", "api_key=REDACTED", "-vvpapi_key=REDACTED", "-vp=token=REDACTED"},
		},
		{
			name:     "quoted parameter value with comma",
			args:     []string{"sts", "stackpack", "install", "-p", `"password=a,b",name=n`},
			expected: []string{"sts", "stackpack", "install", "-p", "password=REDACTED,name=n"},
		},
		{
			name:     "unparsable parameter value is masked completely",
			args:     []string{"sts", "stackpack", "install", "-p", `password="a,b`},
			expected: []string{"sts", "stackpack", "install", "-p", "REDACTED"},
		},
		{
			name:     "other shorthands are untouched",
			args:     []string{"sts", "monitor", "list", "-o", "json", "-v"},
			expected: []string{"sts", "monitor", "list", "-o", "json", "-v"},
		},
		{
			name:     "credentials in URLs",
			args:     []string{"sts", "context", "save", "--url", "https://u:p@example.com", "--url=https://t@example.com"},
			expected: []string{"sts", "context", "save", "--url", "https://REDACTED@example.com", "--url=https://REDACTED@example.com"},
		},
		{
			name:     "no token flags",
			args:     []string{"sts", "monitor", "list", "--url", "https://x", "--name=api-token"},
			expected: []string{"sts", "monitor", "list", "--url", "https://x", "--name=api-token"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]string{}, tt.args...)

			assert.Equal(t, tt.expected, redactTokenArgs(tt.args))
			assert.Equal(t, original, tt.args, "the original arguments must not be modified")
		})
	}
}
