//ff:func feature=external type=test control=iteration dimension=1
//ff:what securityIn 시험 — apiKey 자리, bearer·basic, oauth2는 bearer, 못 보내는 스킴은 ""
package external

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSecurityIn(t *testing.T) {
	cases := []struct {
		s       openapi3.SecurityScheme
		in, key string
	}{
		{openapi3.SecurityScheme{Type: "apiKey", In: "query", Name: "key"}, "apikey-query", "key"},
		{openapi3.SecurityScheme{Type: "apiKey", In: "cookie", Name: "sid"}, "apikey-cookie", "sid"},
		{openapi3.SecurityScheme{Type: "http", Scheme: "Bearer"}, "bearer", "Authorization"},
		{openapi3.SecurityScheme{Type: "http", Scheme: "basic"}, "basic", "Authorization"},
		{openapi3.SecurityScheme{Type: "oauth2"}, "bearer", "Authorization"},
		{openapi3.SecurityScheme{Type: "http", Scheme: "digest"}, "", ""},
		{openapi3.SecurityScheme{Type: "mutualTLS"}, "", ""},
	}
	for i, c := range cases {
		if in, key := securityIn(&c.s); in != c.in || key != c.key {
			t.Errorf("case %d: %q %q, want %q %q", i, in, key, c.in, c.key)
		}
	}
}
