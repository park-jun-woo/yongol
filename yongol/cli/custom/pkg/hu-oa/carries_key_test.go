//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what HUOAL-002와 API 키 — 키를 발급하는 프로젝트에서 키를 선언한 op의 그 헤더만 인증 정보로 본다
package huoa

import (
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCarriesKey(t *testing.T) {
	src := strings.Replace(testSecureAPI, "      operationId: GetMe\n", "      operationId: GetMe\n      security: [{bearerAuth: []}, {apiKey: []}]\n", 1) +
		"    apiKey: {type: apiKey, in: header, name: X-API-Key}\n"
	api := map[string]*openapi.Document{"shop": parseAPI(t, src)}
	files := []hurl.File{parseHurl(t, "tests/smoke.hurl", "GET {{host}}/me\nx-api-key: {{key}}\nHTTP 200\nPOST {{host}}/posts\nX-API-Key: {{key}}\nHTTP 201\nGET {{host}}/me\nX-Other: {{key}}\nHTTP 200\nPOST {{host}}/login\nHTTP 200\n")}
	for keys, want := range map[bool]string{true: "4 7", false: "1 4 7"} {
		ds := slices.DeleteFunc(Check(files, api, keys), func(d diagnostic.Diagnostic) bool { return d.Code != CodeHUOAL002 })
		var at []string
		for _, d := range ds {
			at = append(at, sprint(d.Line))
		}
		if got := strings.Join(at, " "); got != want {
			t.Errorf("keys %v: HUOAL-002 at %s, want %s", keys, got, want)
		}
	}
}
