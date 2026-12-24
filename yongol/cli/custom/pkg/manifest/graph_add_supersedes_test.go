//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what graph.addSupersedes — 연쇄 억제: auth 없음(MFV-006)이 MFV-023을, MFV-023이 MFV-024를 가려 근본 원인 하나만 남는다
package manifest

import (
	"reflect"
	"testing"
)

func TestGraphAddSupersedes(t *testing.T) {
	r := testReport(t, "apiVersion: yongol/v1\nkind: Project\nmetadata:\n  name: demo\n  version: '0.1.0'\nroles: []\nbackend:\n  module: m\n  tangdown: ko\nfrontend:\n  enabled: false\n", Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-006"}) {
		t.Fatalf("diagnostics %v, want only the root cause [MFV-006]", got)
	}
	for _, id := range []RuleID{"MFV-023", "MFV-024"} {
		if by, ok := suppressedBy(r, id); !ok || !reflect.DeepEqual(by, []string{"superseded"}) {
			t.Errorf("%s suppressed by %v (%v), want [superseded]", id, by, ok)
		}
	}
	// With auth present and rate_limit missing, MFV-023 stands and still hides MFV-024.
	r = testReport(t, baseManifest("", "", ""), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-023"}) {
		t.Fatalf("diagnostics %v, want [MFV-023]", got)
	}
	// rate_limit present without Login: MFV-024 is no longer hidden.
	r = testReport(t, baseManifest("", "  http:\n    trusted_proxies: [\"10.0.0.0/8\"]\n  rate_limit:\n    Signup: {rate: 5, period: 1m}\n", ""), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-024"}) {
		t.Fatalf("diagnostics %v, want [MFV-024]", got)
	}
}
