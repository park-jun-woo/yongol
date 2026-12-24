//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what Bearer 키 스킴 — bearerFormat이 키의 접두어 꼴일 때만 키로 읽고, 블록이 없어도 받을 수 없는 요구와 갈리는 접두어는 OAMFV-001
package openapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestCheckBearerKeys(t *testing.T) {
	const doc = `openapi: 3.1.0
info: {title: shop, version: "1"}
paths:
  /a:
    get:
      operationId: Get
      security: %s
      responses:
        "204": {description: ok}
components:
  securitySchemes:
    jwt: {type: http, scheme: bearer, bearerFormat: JWT}
    opaque: {type: http, scheme: bearer, bearerFormat: opaque}
    own: {type: http, scheme: bearer, bearerFormat: tmk1_}
    second: {type: http, scheme: Bearer, bearerFormat: tmk2_}
    key: {type: apiKey, in: header, name: X-API-Key}
`
	for _, tc := range []struct {
		security, use, keys string
		alone, block, other int // findings without the block, with its prefix tmk1_, with shop_
	}{
		{"[{jwt: []}, {opaque: []}]", "{[] [] true false []}", "[]", 0, 0, 0},
		{"[{own: []}]", "{[Authorization] [[]] false false []}", "[tmk1_]", 0, 0, 1},
		{"[{jwt: []}, {own: [a]}]", "{[Authorization] [[a]] true false []}", "[tmk1_]", 0, 0, 1},
		{"[{own: [], jwt: []}]", "{[Authorization] [[]] false true []}", "[tmk1_]", 1, 1, 1},
		{"[{own: []}, {key: []}]", "{[Authorization X-Api-Key] [[] []] false false []}", "[tmk1_]", 1, 1, 1},
		{"[{own: []}, {second: []}]", "{[Authorization] [[] []] false false []}", "[tmk1_ tmk2_]", 1, 1, 1},
		{"[{key: []}]", "{[X-Api-Key] [[]] false false []}", "[]", 0, 0, 0},
	} {
		d, ds := Parse("api/openapi.yaml", []byte(strings.Replace(doc, "%s", tc.security, 1)))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", tc.security, ds)
		}
		op := d.T.Paths.Value("/a").Get
		if use, keys := fmt.Sprint(KeyUseOf(d.T, op)), fmt.Sprint(BearerKeys(d.T, op)); use != tc.use || keys != tc.keys {
			t.Errorf("%s: got %s %s, want %s %s", tc.security, use, keys, tc.use, tc.keys)
		}
		block := func(prefix string) *manifest.Manifest {
			return &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{APIKey: &manifest.APIKey{Prefix: prefix}}}}
		}
		got := []int{len(CheckManifest(d, &manifest.Manifest{})), len(CheckManifest(d, block("tmk1_"))), len(CheckManifest(d, block("shop_")))}
		if fmt.Sprint(got) != fmt.Sprint([]int{tc.alone, tc.block, tc.other}) {
			t.Errorf("%s: findings %v", tc.security, got)
		}
	}
}
