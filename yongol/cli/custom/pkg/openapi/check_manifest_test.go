//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what KeyUseOf·CheckManifest — 보안 요구마다 키 헤더·권한·토큰 허용, 묶인 스킴, 두 헤더, 키를 읽지 않는 자리의 스킴(쿠키 제외)만 OAMFV-001, 블록이 없으면 진단 없음
package openapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestCheckManifest(t *testing.T) {
	with := &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{APIKey: &manifest.APIKey{Prefix: "shop_", Table: "api_keys"}}}}
	const doc = `openapi: 3.1.0
info: {title: shop, version: "1"}
security: [{bearer: []}, {key: []}]
paths:
  /a:
    get:
      operationId: Get
%s      responses:
        "204": {description: ok}
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
    key: {type: apiKey, in: header, name: x-api-key}
    other: {type: apiKey, in: header, name: X-Other}
    query: {type: apiKey, in: query, name: key}
    cookie: {type: apiKey, in: cookie, name: access}
    header: {type: apiKey, in: header, name: authorization}
    spaced: {type: apiKey, in: header, name: X API Key}
`
	for _, tc := range []struct {
		security, want string
		bad            bool
	}{
		{"", "{[X-Api-Key] [[]] true false []}", false},
		{"[]", "{[] [] false false []}", false},
		{"[{bearer: []}]", "{[] [] true false []}", false},
		{"[{key: []}]", "{[X-Api-Key] [[]] false false []}", false},
		{"[{key: []}, {}]", "{[X-Api-Key] [[]] false false []}", false},
		{"[{key: [a, b]}, {key: [c]}, {bearer: []}]", "{[X-Api-Key] [[a b] [c]] true false []}", false},
		{"[{query: []}, {cookie: []}, {header: []}]", "{[] [] true false [header query]}", true},
		{"[{cookie: []}]", "{[] [] true false []}", false},
		{"[{bearer: []}, {spaced: []}]", "{[] [] true false [spaced]}", true},
		{"[{key: [], bearer: []}]", "{[X-Api-Key] [[]] false true []}", true},
		{"[{key: []}, {other: []}]", "{[X-Api-Key X-Other] [[] []] false false []}", true},
	} {
		line := ""
		if tc.security != "" {
			line = "      security: " + tc.security + "\n"
		}
		d, ds := Parse("api/openapi.yaml", []byte(strings.Replace(doc, "%s", line, 1)))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", tc.security, ds)
		}
		if got := fmt.Sprint(KeyUseOf(d.T, d.T.Paths.Value("/a").Get)); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.security, got, tc.want)
		}
		found := CheckManifest(d, with)
		if (len(found) == 1 && found[0].Code == CodeKeySecurity && found[0].Line == 7) != tc.bad || !tc.bad && len(found) != 0 {
			t.Errorf("%s: %v", tc.security, found)
		}
		if none := CheckManifest(d, &manifest.Manifest{}); len(none) != 0 {
			t.Errorf("%s: without the block: %v", tc.security, none)
		}
	}
}
