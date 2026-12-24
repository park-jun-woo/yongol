//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Check 브랜드 자산 — 바른 metadata는 진단 없음, 틀린 title·경로·확장자는 MFV-053..055를 그 키 위치에 낸다
package manifest

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckBrand(t *testing.T) {
	ok := baseManifest("", "  rate_limit:\n    Login: {rate: 5, period: 1m}\n  http:\n    trusted_proxies: [\"127.0.0.1/32\"]\n", "")
	ok = strings.Replace(ok, "  name: demo\n", "  name: demo\n  title: Demo Shop\n  logo: assets/logo.svg\n  images: assets/images\n", 1)
	if r := testReport(t, ok, Options{}); len(r.Diagnostics) != 0 {
		t.Fatalf("valid brand metadata: %v", r.Diagnostics)
	}
	bad := "metadata:\n  name: demo\n  title: \" \"\n  logo: assets/logo.gif\n  images: ../images\n"
	want := map[string]diagnostic.Pos{
		CodeMFV053: {File: "manifest.yaml", Line: 3, Col: 3},
		CodeMFV054: {File: "manifest.yaml", Line: 5, Col: 3},
		CodeMFV055: {File: "manifest.yaml", Line: 4, Col: 3},
	}
	for _, d := range testReport(t, bad, Options{}).Diagnostics {
		pos, mine := want[d.Code]
		if mine && d.Pos != pos {
			t.Errorf("%s at %v, want %v", d.Code, d.Pos, pos)
		}
		delete(want, d.Code)
	}
	if len(want) != 0 {
		t.Errorf("not reported: %v", want)
	}
}
