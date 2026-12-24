//ff:func feature=external type=test control=iteration dimension=1
//ff:what serverURL 시험 — 첫 server, 변수 기본값, 상대 주소는 URL 원본에서만 풂
package external

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestServerURL(t *testing.T) {
	doc := func(url string) *openapi3.T {
		return &openapi3.T{Servers: openapi3.Servers{{URL: url}}}
	}
	cases := []struct {
		doc          *openapi3.T
		source, want string
	}{
		{&openapi3.T{}, "a.yaml", ""},
		{doc("https://api.example.com/v1/"), "a.yaml", "https://api.example.com/v1"},
		{doc("/api/v3"), "a.yaml", ""},
		{doc("/api/v3"), "https://petstore.example.com/openapi.json", "https://petstore.example.com/api/v3"},
		{&openapi3.T{Servers: openapi3.Servers{{URL: "https://{env}.example.com", Variables: map[string]*openapi3.ServerVariable{"env": {Default: "prod"}}}}}, "a.yaml", "https://prod.example.com"},
	}
	for i, c := range cases {
		if got := serverURL(c.doc, c.source); got != c.want {
			t.Errorf("case %d: %q, want %q", i, got, c.want)
		}
	}
}
