//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what CheckManifest 통문 인증 — operation마다 security: []와 필수 문자열 헤더 X-Tongmun-Email, 선언한 X-Tongmun-Services의 같은 조건, 토큰 종류 금지(OAMFV-001), jwt에서는 보지 않음
package openapi

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestCheckTongmun(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: shop, version: "1"}
security: [{bearer: []}]
paths:
  /a:
    parameters: [SHARED]
    get:
      operationId: Get
      OP
      responses:
        "204": {description: ok}
components:
  parameters:
    Email: {name: X-Tongmun-Email, in: header, required: true, schema: {$ref: '#/components/schemas/Text'}}
  schemas:
    Text: {type: string}
  securitySchemes:
    bearer: {type: http, scheme: bearer}
`
	const (
		email    = "{name: X-Tongmun-Email, in: header, required: true, schema: {type: string}}"
		services = "{name: X-Tongmun-Services, in: header, required: true, schema: {type: string}}"
		open     = "security: []\n      "
	)
	own := func(params string) string { return open + "parameters: [" + params + "]" }
	for _, tc := range []struct {
		name, shared, op string
		want             int
	}{
		{"own header", "", own(email), 0},
		{"path header", email, open + "summary: s", 0},
		{"ref", "", own("{$ref: '#/components/parameters/Email'}"), 0},
		{"any case", "", own("{name: x-tongmun-email, in: header, required: true, schema: {type: string}}"), 0},
		{"both headers", services, own(email), 0},
		{"no header", "", open + "summary: s", 1},
		{"query", "", own(strings.Replace(email, "in: header", "in: query", 1)), 1},
		{"not required", "", own(strings.Replace(email, "required: true", "required: false", 1)), 1},
		{"required omitted", "", own(strings.Replace(email, "required: true, ", "", 1)), 1},
		{"integer", "", own(strings.Replace(email, "type: string", "type: integer", 1)), 1},
		{"nullable", "", own(strings.Replace(email, "type: string", "type: [string, 'null']", 1)), 1},
		{"own one wins over the path", email, own(strings.Replace(email, "required: true", "required: false", 1)), 1},
		{"optional services", "", own(email + ", " + strings.Replace(services, "required: true", "required: false", 1)), 1},
		{"services in query", "", own(email + ", " + strings.Replace(services, "in: header", "in: query", 1)), 1},
		{"services as a list", "", own(email + ", " + strings.Replace(services, "{type: string}", "{type: array, items: {type: string}}", 1)), 1},
		{"security omitted", email, "summary: s", 1},
		{"bearer", email, "security: [{bearer: []}]", 1},
		{"optional bearer", email, "security: [{}, {bearer: []}]", 1},
		{"token type", email, open + "x-yongol-token-type: access", 1},
		{"nothing", "", "summary: s", 2},
	} {
		src := strings.Replace(strings.Replace(doc, "SHARED", tc.shared, 1), "OP", tc.op, 1)
		d, ds := Parse("api/openapi.yaml", []byte(src))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", tc.name, ds)
		}
		found := CheckManifest(d, &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{Type: "tongmun"}}})
		if len(found) != tc.want {
			t.Errorf("%s: got %v, want %d", tc.name, found, tc.want)
		}
		for _, f := range found {
			if f.Code != CodeKeySecurity || f.Line != 8 || f.OperationID != "Get" {
				t.Errorf("%s: %+v", tc.name, f)
			}
		}
		if none := CheckManifest(d, &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{Type: "jwt"}}}); len(none) != 0 {
			t.Errorf("%s: with jwt: %v", tc.name, none)
		}
	}
}
