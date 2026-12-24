//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what 여러 계약의 목록: 목록 꼴·프레임워크·프런트엔드·HTTP 인증 의무의 진단과 위치
package manifest

import (
	"slices"
	"strings"
	"testing"
)

func TestCheckControllers(t *testing.T) {
	good := baseManifest("", "  rate_limit:\n    Login: {rate: 5, period: 1m}\n  http:\n    trusted_proxies: ['10.0.0.0/8']\n  controller: [openapi, opencli]\n", "")
	if r := testReport(t, good, Options{}); !r.Generable || len(r.Diagnostics) != 0 {
		t.Fatalf("both contracts: %v", r.Diagnostics)
	}
	for _, tc := range []struct{ from, to, want string }{
		{"[openapi, opencli]", "[opencli, openapi]", ""},
		{"[openapi, opencli]", "[openapi]", "MFV-075 fewer than two"},
		{"[openapi, opencli]", "[]", "MFV-075 fewer than two"},
		{"[openapi, opencli]", "[openapi, openapi]", `MFV-075 "openapi" twice`},
		{"[openapi, opencli]", "[openapi, asyncapi]", ""},
		{"[openapi, opencli]", "[asyncapi, opencli, openapi]", ""},
		{"[openapi, opencli]", "asyncapi", ""},
		{"[openapi, opencli]", "[asyncapi]", "MFV-075 fewer than two"},
		{"[openapi, opencli]", "[openapi, grpc]", `MFV-075 "grpc", which is not one of openapi, opencli, asyncapi`},
		{"[openapi, opencli]", "grpc", "MFV-075 must be one of openapi, opencli, asyncapi"},
		{"[openapi, opencli]", "{openapi: true}", "MFP-004 must be a string"},
		{"  controller:", "  framework: gin\n  controller:", "MFV-005 backend.framework is omitted"},
		{"enabled: false", "enabled: true", CodeMFV076},
		{"  rate_limit:\n    Login: {rate: 5, period: 1m}\n", "", CodeMFV023},
	} {
		var got []string
		for _, d := range specsDiagsBare(t, strings.Replace(good, tc.from, tc.to, 1)) {
			got = append(got, d.Code+" "+d.Message)
		}
		code, text, _ := strings.Cut(tc.want, " ")
		hit := func(s string) bool { return strings.HasPrefix(s, code) && strings.Contains(s, text) }
		if tc.want == "" && len(got) > 0 || tc.want != "" && (len(got) != 1 || !slices.ContainsFunc(got, hit)) {
			t.Errorf("%q: want one %q, got %v", tc.to, tc.want, got)
		}
	}
}
