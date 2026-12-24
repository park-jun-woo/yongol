//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Check — 모든 규칙을 통과하는 manifest는 진단 없이 생성 가능하다
package manifest

import "testing"

func TestCheck(t *testing.T) {
	r := testReport(t, baseManifest("", "  http:\n    trusted_proxies: [\"127.0.0.1/32\"]\n  rate_limit:\n    Login: {rate: 5, period: 1m, key: ip}\n", ""), Options{})
	if len(r.Diagnostics) != 0 || !r.Generable {
		t.Fatalf("want clean, got %v", r.Diagnostics)
	}
	if len(r.Invariants) == 0 {
		t.Fatal("graph produced no invariant verdicts")
	}
	for _, v := range r.Invariants {
		if v.Verdict <= 0 {
			t.Errorf("invariant %s/%s verdict %v, want > 0", v.Invariant, v.Level, v.Verdict)
		}
	}
}
