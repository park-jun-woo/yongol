//ff:func feature=manifest type=test control=sequence
//ff:what Check 프런트엔드 꺼짐 — enabled: false면 프런트엔드 키(lang, framework, auth)가 틀리거나 로고가 없어도 진단 없음. 같은 키로 enabled: true면 각 규칙이 낸다
package manifest

import (
	"reflect"
	"strings"
	"testing"
)

func TestCheckFrontOff(t *testing.T) {
	limits := "  http:\n    trusted_proxies: [\"10.0.0.0/8\"]\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n"
	tail := "  lang: js\n  framework: vue\n  auth: {store: sessionStorage, role_field: Nope}\nadmin: {route_prefix: /admin}\nshop: {route_prefix: /shop}\n"
	off := baseManifest("", limits, tail)
	if r := testReport(t, off, Options{}); len(r.Diagnostics) != 0 {
		t.Fatalf("enabled: false ignores the frontend keys: %v", r.Diagnostics)
	}
	on := strings.Replace(off, "  enabled: false\n", "  enabled: true\n", 1)
	want := []string{"MFV-061", "MFV-052", "MFV-052", "MFV-019", "MFV-020"}
	if got := diagCodes(testReport(t, on, Options{})); !reflect.DeepEqual(got, want) {
		t.Errorf("enabled: true: %v, want %v", got, want)
	}
}
