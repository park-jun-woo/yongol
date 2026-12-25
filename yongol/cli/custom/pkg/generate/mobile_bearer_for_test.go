//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileBearerFor — 실효 보안별 Bearer 요구: 빈 목록만 공개, 빈 요구({})는 공개가 아님, Bearer 하나, 지원하지 않는 조합의 거절
package generate

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMobileBearerFor(t *testing.T) {
	for _, tc := range []struct {
		name, doc, op, mode string
		bearer, refused     bool
	}{
		{"no security", "[]", "", "", false, false},
		{"public operation", "[{token: []}]", "[]", "", false, false},
		{"empty requirement", "[{token: []}]", "[{}]", "", false, true},
		{"empty requirement of the document", "[{}]", "", "", false, true},
		{"bearer or empty", "[]", "[{token: []}, {}]", "", true, false},
		{"empty or key", "[]", "[{}, {key: []}]", "", false, true},
		{"pair or empty", "[]", "[{token: [], key: []}, {}]", "", false, true},
		{"bearer or empty with cookie", "[]", "[{token: []}, {}]", "cookie", false, true},
		{"bearer", "[{token: []}]", "", "", true, false},
		{"bearer or key", "[]", "[{key: []}, {token: []}]", "", true, false},
		{"key alone", "[]", "[{key: []}]", "", false, true},
		{"bearer and key", "[]", "[{token: [], key: []}]", "", false, true},
		{"bearer with cookie", "[]", "[{token: []}]", "cookie", false, true},
	} {
		src := "openapi: 3.1.0\ninfo: {title: a, version: \"1\"}\nsecurity: " + tc.doc +
			"\ncomponents: {securitySchemes: {token: {type: http, scheme: bearer}, key: {type: apiKey, in: header, name: X-Key}}}\n" +
			"paths:\n  /a:\n    get:\n      operationId: Read\n      responses: {\"204\": {description: ok}}\n"
		if tc.op != "" {
			src += "      security: " + tc.op + "\n"
		}
		doc, err := openapi3.NewLoader().LoadFromData([]byte(src))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got, err := mobileBearerFor(doc, doc.Paths.Value("/a").Get, tc.mode, diagnostic.Pos{})
		if got != tc.bearer || (err != nil) != tc.refused {
			t.Errorf("%s: got %v, %v; want bearer %v, refused %v", tc.name, got, err, tc.bearer, tc.refused)
		}
	}
}
