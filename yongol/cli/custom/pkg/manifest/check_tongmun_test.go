//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what 통문 인증 — openapi, openapi+opencli, openapi+opencli+asyncapi에서 type만 적으면 진단이 없고, 다른 계약과 JWT 전용 옵션은 MFV-007, 면제한 의무는 jwt·none·누락에서 그대로 선다
package manifest

import (
	"fmt"
	"testing"
)

func TestCheckTongmun(t *testing.T) {
	const tongmun = "  auth:\n    type: tongmun\n"
	for _, tc := range []struct {
		name, auth, extra, tail string
		want                    []string
	}{
		{"openapi by default", tongmun, "", "", nil},
		{"openapi", tongmun, "  controller: openapi\n", "", nil},
		{"openapi and opencli", tongmun, "  controller: [openapi, opencli]\n", "", nil},
		{"order does not matter", tongmun, "  controller: [opencli, openapi]\n", "", nil},
		{"opencli", tongmun, "  controller: opencli\n", "", []string{"MFV-007"}},
		{"asyncapi", tongmun, "  controller: [openapi, asyncapi]\n  ws: {port: 8081}\n", "", []string{"MFV-007"}},
		{"all three", tongmun, "  controller: [openapi, opencli, asyncapi]\n  ws: {port: 8081}\n", "", nil},
		{"all three reversed", tongmun, "  controller: [asyncapi, opencli, openapi]\n  ws: {port: 8081}\n", "", nil},
		{"all three with a jwt option", tongmun + "    secret_env: JWT_SECRET\n", "  controller: [openapi, opencli, asyncapi]\n  ws: {port: 8081}\n", "", []string{"MFV-007"}},
		{"secret_env", tongmun + "    secret_env: JWT_SECRET\n", "", "", []string{"MFV-007"}},
		{"written empty", tongmun + "    user_table: \"\"\n    claims:\n", "", "", []string{"MFV-007", "MFV-007"}},
		{"block once", tongmun + "    cookie: {same_site: Lax, access_name: __Host-a}\n", "", "", []string{"MFV-007"}},
		{"mode, ttl and mfa off", tongmun + "    mode: bearer\n    access_token_ttl: 15m\n    mfa: {enabled: false}\n", "", "", []string{"MFV-007", "MFV-007", "MFV-007"}},
		{"app", tongmun, "", "admin: {route_prefix: /admin, auth_mode: bearer, roles: [admin]}\n", []string{"MFV-007", "MFV-007"}},
		{"app without auth", tongmun, "", "admin: {route_prefix: /admin}\n", nil},
		{"a written limit is still judged", tongmun, "  http: {trusted_proxies: [\"10.0.0.0/8\"]}\n  rate_limit:\n    List: {rate: 0, period: 1m}\n", "", []string{"MFV-025"}},
		{"jwt keeps its duties", "  auth:\n    type: jwt\n", "", "", []string{"MFV-011", "MFV-012", "MFV-023"}},
		{"none keeps them too", "  auth:\n    type: none\n", "", "", []string{"MFV-007", "MFV-011", "MFV-012", "MFV-023"}},
		{"no auth", "  lang: go\n", "", "", []string{"MFV-006"}},
	} {
		r := testReport(t, baseManifest(tc.auth, tc.extra, tc.tail), Options{})
		got := map[string]int{}
		for _, code := range diagCodes(r) {
			got[code]++
		}
		want := map[string]int{}
		for _, code := range tc.want {
			want[code]++
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: got %v, want %v", tc.name, r.Diagnostics, tc.want)
		}
	}
	r := testReport(t, baseManifest(tongmun, "", ""), Options{})
	for _, id := range []RuleID{"MFV-011", "MFV-012", "MFV-023", "MFV-024"} {
		if by, ok := suppressedBy(r, id); !ok || fmt.Sprint(by) != "[except X-TONGMUN]" {
			t.Errorf("%s suppressed by %v, want [except X-TONGMUN]", id, by)
		}
	}
	e := Resolve(mustParse(t, baseManifest(tongmun, "", "")).Manifest)
	if e.AuthMode != "" || e.SecretEnv != "" || len(e.Tokens) != 0 || len(e.Transports) != 0 {
		t.Errorf("tongmun has no token: %+v", e)
	}
}
