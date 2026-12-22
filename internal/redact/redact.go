// Package redact decides which names (JSON fields, command-line parameters) hold secrets, so that logs and debug
// output can mask their values. The same rules are used everywhere, so a value masked in one place is not printed
// in another.
package redact

import (
	"net/url"
	"strings"
	"unicode"
)

// Value replaces masked secrets.
const Value = "REDACTED"

//nolint:goconst // the name lists are easier to review as literals
var (
	// secretSubstrings are unambiguous in any spelling, also in compound names such as "apitoken" or "db_password".
	secretSubstrings = []string{"token", "secret", "passw", "pwd", "passphrase", "credential", "bearer",
		"apikey", "api_key", "api-key", "privatekey", "private_key", "accesskey", "access_key"}
	// secretParts must be a whole part of the name, e.g. "auth" matches "auth" or "oAuth" but not "author".
	secretParts = []string{"auth", "authorization", "jwt", "pass"}
	// keyQualifiers mark a "key" as a secret, e.g. licenseKey or sshKey. A bare "key" or e.g. "sortKey" in a
	// response is common and not a secret, e.g. in topic messages.
	keyQualifiers = []string{"api", "private", "access", "secret", "license", "client", "signing", "encryption",
		"routing", "integration", "genie", "ssh", "auth"}
)

// URL masks the user info (e.g. "user:password@") of a URL. Values that are not URLs are returned unchanged.
func URL(raw string) string {
	if !strings.Contains(raw, "@") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	u.User = url.User(Value)
	return u.String()
}

// IsSensitiveName reports whether a field name holds a secret. It is used for data that the server returns.
func IsSensitiveName(name string) bool {
	lower := strings.ToLower(name)
	for _, s := range secretSubstrings {
		if strings.Contains(lower, s) {
			return true
		}
	}
	parts := nameParts(name)
	for i, part := range parts {
		for _, s := range secretParts {
			if part == s {
				return true
			}
		}
		if i > 0 && (part == "key" || part == "keys") {
			for _, q := range keyQualifiers {
				if parts[i-1] == q {
					return true
				}
			}
		}
	}
	return false
}

// IsSensitiveRequestName reports whether a name in data that the user sends holds a secret: request bodies and
// command-line parameters. Any key counts, e.g. the license key (`{"key": ...}`) or a stackpack parameter
// "integrationKey", as what users send is more likely to be a secret than what the server returns.
func IsSensitiveRequestName(name string) bool {
	if IsSensitiveName(name) {
		return true
	}
	parts := nameParts(name)
	return len(parts) > 0 && (parts[len(parts)-1] == "key" || parts[len(parts)-1] == "keys")
}

// nameParts splits a name on separators and camelCase boundaries, e.g. "X-API-ServiceBearer" into
// [x api service bearer] and "APIToken" into [api token].
func nameParts(name string) []string {
	var parts []string
	var current []rune
	runes := []rune(name)
	flush := func() {
		if len(current) > 0 {
			parts = append(parts, strings.ToLower(string(current)))
			current = current[:0]
		}
	}
	for i, r := range runes {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			flush()
			continue
		case unicode.IsUpper(r) && i > 0 &&
			(unicode.IsLower(runes[i-1]) || (i+1 < len(runes) && unicode.IsLower(runes[i+1]) && unicode.IsUpper(runes[i-1]))):
			flush()
		}
		current = append(current, r)
	}
	flush()
	return parts
}
