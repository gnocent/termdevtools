package history

import (
	"strings"
	"testing"
)

func TestOmitBody(t *testing.T) {
	big := func(n int) []byte {
		return []byte(`{"q":"` + strings.Repeat("a", n-8) + `"}`)
	}
	tests := []struct {
		name     string
		path     string
		typed    string
		resolved string
		want     string
	}{
		{"empty body", "_search", "", "", ""},
		{"ordinary search", "idx/_search", `{"query":{"match_all":{}}}`, `{"query":{"match_all":{}}}`, ""},
		{"index named like a log", "_security_logs/_search", `{}`, `{}`, ""},
		{"index segment security", "security/_search", `{}`, `{}`, ""},

		{"security api", "_security/user/bob", `{}`, `{}`, NoBodySecret},
		{"security api, no body", "_security/_authenticate", ``, ``, ""},
		{"leading slash", "/_security/user/bob", `{}`, `{}`, NoBodySecret},
		{"query string", "_security/user?pretty", `{}`, `{}`, NoBodySecret},
		{"fragment", "_security#x", `{}`, `{}`, NoBodySecret},
		{"upper case", "_SECURITY/user", `{}`, `{}`, NoBodySecret},
		{"encoded underscore", "%5Fsecurity/user", `{}`, `{}`, NoBodySecret},
		{"encoded slash", "_xpack%2Fsecurity/user", `{}`, `{}`, NoBodySecret},
		{"double slash", "//_security/user", `{}`, `{}`, NoBodySecret},
		{"xpack", "_xpack/security/user", `{}`, `{}`, NoBodySecret},
		{"opensearch", "_plugins/_security/api/internalusers", `{}`, `{}`, NoBodySecret},
		{"opendistro", "_opendistro/_security/api", `{}`, `{}`, NoBodySecret},
		{"connector secret", "_connector/_secret", `{"value":"x"}`, `{"value":"x"}`, NoBodySecret},
		{"bad escape", "_search%zz", `{}`, `{}`, NoBodySecret},
		{"dot dot", "foo/../_security", `{}`, `{}`, NoBodySecret},
		{"xpack other api", "_xpack/usage", `{}`, `{}`, ""},

		{"password", "i/_doc", `{"password":"x"}`, `{"password":"x"}`, NoBodySecret},
		{"Authorization", "i/_doc", `{"Authorization":"x"}`, `{"Authorization":"x"}`, NoBodySecret},
		{"apiKey", "i/_doc", `{"apiKey":"x"}`, `{"apiKey":"x"}`, NoBodySecret},
		{"X-Api-Key", "i/_doc", `{"X-Api-Key":"x"}`, `{"X-Api-Key":"x"}`, NoBodySecret},
		{"accessKey", "i/_doc", `{"accessKey":"x"}`, `{"accessKey":"x"}`, NoBodySecret},
		{"private_key", "i/_doc", `{"private_key":"x"}`, `{"private_key":"x"}`, NoBodySecret},
		{"client_secret", "i/_doc", `{"client_secret":"x"}`, `{"client_secret":"x"}`, NoBodySecret},
		{"access_token", "i/_doc", `{"access_token":"x"}`, `{"access_token":"x"}`, NoBodySecret},
		{"credentials", "i/_doc", `{"db_credentials":1}`, `{"db_credentials":1}`, NoBodySecret},
		{"nested object", "i/_doc", `{"a":{"b":{"password":"x"}}}`, `{"a":{"b":{"password":"x"}}}`, NoBodySecret},
		{"in array", "i/_doc", `{"a":[1,{"x":[{"token":"t"}]}]}`, `{"a":[1,{"x":[{"token":"t"}]}]}`, NoBodySecret},
		{"top-level array", "i/_doc", `[{"password":"x"}]`, `[{"password":"x"}]`, NoBodySecret},
		{"duplicated key", "i/_doc", `{"password":"x","password":"y","a":1}`, `{"password":"x","password":"y","a":1}`, NoBodySecret},
		{"escaped key", "i/_doc", `{"password":"x"}`, `{"password":"x"}`, NoBodySecret},
		{"secret after plain keys", "i/_doc", `{"a":1,"b":[1,2],"c":{"d":2},"token":"t"}`, `{"a":1,"b":[1,2],"c":{"d":2},"token":"t"}`, NoBodySecret},
		{"url with password", "i/_doc", `{"u":"https://u:p@host/x"}`, `{"u":"https://u:p@host/x"}`, NoBodySecret},
		{"url in array", "i/_doc", `{"u":["x","https://u:p@host"]}`, `{"u":["x","https://u:p@host"]}`, NoBodySecret},
		{"secret only after resolution", "i/_doc", `{"k":"${v}"}`, `{"password":"x"}`, NoBodySecret},

		{"tokenizer", "i/_analyze", `{"tokenizer":"standard"}`, `{"tokenizer":"standard"}`, ""},
		{"token_filter", "i/_analyze", `{"token_filter":["lowercase"]}`, `{"token_filter":["lowercase"]}`, ""},
		{"max_tokens", "i/_search", `{"max_tokens":5}`, `{"max_tokens":5}`, ""},
		{"value mentions password", "i/_doc", `{"note":"password reset"}`, `{"note":"password reset"}`, ""},
		{"url without password", "i/_doc", `{"u":"https://host:9200/x"}`, `{"u":"https://host:9200/x"}`, ""},
		{"url with user only", "i/_doc", `{"u":"https://u@host/x"}`, `{"u":"https://u@host/x"}`, ""},
		{"key only inside string", "i/_doc", `{"a":"\"password\":1"}`, `{"a":"\"password\":1"}`, ""},

		{"truncated json", "i/_doc", `{"a":`, `{"a":`, NoBodySecret},
		{"not json", "i/_doc", `hello`, `hello`, NoBodySecret},
		{"two objects", "_bulk", `{"a":1}{"password":2}`, `{"a":1}{"password":2}`, NoBodySecret},
		{"ndjson", "_bulk", "{\"index\":{}}\n{\"a\":1}\n", "{\"index\":{}}\n{\"a\":1}\n", NoBodySecret},
		{"triple quotes", "i/_doc", `{"a":"""x"""}`, `{"a":"""x"""}`, NoBodySecret},

		{"16 KiB exactly", "i/_doc", string(big(16384)), string(big(16384)), ""},
		{"16 KiB + 1", "i/_doc", string(big(16385)), string(big(16385)), NoBodySize},
		{"secret wins over size", "_security/x", string(big(16385)), string(big(16385)), NoBodySecret},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := OmitBody(tc.path, []byte(tc.typed), []byte(tc.resolved)); got != tc.want {
				t.Errorf("OmitBody(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}
