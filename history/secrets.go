package history

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// Values of Entry.NoBody: why a body was not written to the log.
const (
	NoBodySecret = "secret"
	NoBodySize   = "size"
)

// maxBodySize is the largest typed body that is kept, in bytes.
const maxBodySize = 16 * 1024

// secretPaths are the API prefixes whose bodies carry credentials, as
// lowercase decoded segments.
var secretPaths = [][]string{
	{"_security"},
	{"_xpack", "security"},
	{"_plugins", "_security"},
	{"_opendistro", "_security"},
	{"_connector", "_secret"},
}

// secretKeyParts are searched in a key written in lowercase, without "_" and
// "-"; secretKeySuffix must end it.
var secretKeyParts = []string{
	"passw", "secret", "credential", "apikey", "accesskey", "privatekey", "authorization",
}

const secretKeySuffix = "token"

// userinfoURL matches a "scheme://user:password@" in a string value.
var userinfoURL = regexp.MustCompile(`://[^/?#\s@]*:[^/?#\s@]*@`)

// OmitBody returns why the body of a request must not be logged, or "" when
// it can be: NoBodySecret or NoBodySize. sentPath is the path as sent
// (variables replaced, possibly with "?…" or "#…"); resolved, the body as
// sent, is the one inspected; typed, as written by the user, is the one
// logged and only its size matters. Whatever cannot be read is treated as
// secret. Without a body there is nothing to omit.
func OmitBody(sentPath string, typed, resolved []byte) string {
	if len(bytes.TrimSpace(resolved)) == 0 {
		return ""
	}
	if secretPath(sentPath) || secretBody(resolved) {
		return NoBodySecret
	}
	if len(typed) > maxBodySize {
		return NoBodySize
	}
	return ""
}

// secretPath reports whether the path sent starts with a security API, or
// cannot be decoded. It reads the path the way the HTTP client sends it:
// without fragment and query, percent-decoded, case-insensitive.
func secretPath(p string) bool {
	p, _, _ = strings.Cut(p, "#")
	p, _, _ = strings.Cut(p, "?")
	decoded, err := url.PathUnescape(p)
	if err != nil {
		return true
	}
	var segments []string
	for _, s := range strings.Split(strings.ToLower(decoded), "/") {
		if s == "." || s == ".." {
			return true
		}
		if s != "" {
			segments = append(segments, s)
		}
	}
	for _, prefix := range secretPaths {
		if len(segments) >= len(prefix) && equalSegments(segments[:len(prefix)], prefix) {
			return true
		}
	}
	return false
}

func equalSegments(a, b []string) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// secretBody reports whether body is not one valid JSON value, or holds a
// secret key at any depth (duplicated keys included, so it walks the tokens
// instead of decoding into a map) or a URL with a password in a value.
func secretBody(body []byte) bool {
	if !json.Valid(body) {
		return true
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	// One entry per open container: whether it is an object, and how many
	// tokens (keys and values, a container counting as one) it has had.
	type level struct {
		object bool
		n      int
	}
	var stack []level
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return false
		}
		if err != nil {
			return true
		}
		if d, ok := tok.(json.Delim); ok && (d == '}' || d == ']') {
			stack = stack[:len(stack)-1]
			continue
		}
		isKey := false
		if n := len(stack); n > 0 {
			isKey = stack[n-1].object && stack[n-1].n%2 == 0
			stack[n-1].n++
		}
		switch v := tok.(type) {
		case json.Delim:
			stack = append(stack, level{object: v == '{'})
		case string:
			if isKey && secretKey(v) {
				return true
			}
			if !isKey && userinfoURL.MatchString(v) {
				return true
			}
		}
	}
}

func secretKey(key string) bool {
	k := strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(key))
	if strings.HasSuffix(k, secretKeySuffix) {
		return true
	}
	for _, part := range secretKeyParts {
		if strings.Contains(k, part) {
			return true
		}
	}
	return false
}
