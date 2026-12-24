//ff:func feature=manifest type=test control=sequence
//ff:what judgment.rebuttal — 면제(X-PROXY)가 성립하면 반박이 꺾여 Suppression, 성립하지 않으면 근거를 단 진단
package manifest

import (
	"reflect"
	"testing"
)

func TestJudgmentRebuttal(t *testing.T) {
	limits := "  rate_limit:\n    Login: {rate: 5, period: 1m}\n"
	// No trusted proxies: the exception does not hold, MFL-008 stands with its basis.
	r := testReport(t, baseManifest("", limits, ""), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFL-008"}) {
		t.Fatalf("diagnostics %v, want [MFL-008]", got)
	}
	if want := []string{"except X-PROXY does not hold", "not waived"}; !reflect.DeepEqual(r.Diagnostics[0].Basis, want) {
		t.Errorf("basis %v, want %v", r.Diagnostics[0].Basis, want)
	}
	// Trusted proxies declared: the except node defeats the rebuttal in the graph.
	r = testReport(t, baseManifest("", limits+"  http:\n    trusted_proxies: [\"10.0.0.0/8\"]\n", ""), Options{})
	if len(r.Diagnostics) != 0 {
		t.Fatalf("diagnostics %v, want none", r.Diagnostics)
	}
	if by, ok := suppressedBy(r, "MFL-008"); !ok || !reflect.DeepEqual(by, []string{"except X-PROXY"}) {
		t.Errorf("MFL-008 suppressed by %v (%v), want [except X-PROXY]", by, ok)
	}
}
