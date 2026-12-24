//ff:func feature=manifest type=test control=iteration dimension=2
//ff:what graph.addSupersedes — 모르는 앱 auth_mode 또는 auth.mode(MFV-010)는 쿠키 판정에 기대는 MFV-022·MFL-007·MFL-004를 가린다
package manifest

import (
	"reflect"
	"testing"
)

func TestGraphAddSupersedesMode(t *testing.T) {
	auth := func(mode string) string {
		return "  auth:\n    type: jwt\n    mode: " + mode + "\n    user_table: users\n    claims: {ID: id:int64}\n    cookie: {access_name: sid}\n    csrf: {enabled: false}\n"
	}
	limits := "  http:\n    trusted_proxies: [\"10.0.0.0/8\"]\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n"
	r := testReport(t, baseManifest(auth("jwt"), limits, ""), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-010"}) {
		t.Fatalf("diagnostics %v, want [MFV-010]", got)
	}
	for _, id := range []RuleID{"MFL-007", "MFL-004"} {
		if _, ok := suppressedBy(r, id); !ok {
			t.Errorf("%s not suppressed; an unknown mode must hide the cookie judgments", id)
		}
	}

	// Exercise each priority edge while its target has no cookie exemption.
	for _, tc := range []struct {
		mode, app, cause string
		targets          []RuleID
	}{
		{"jwt", "cookie", "MFV-010", []RuleID{"MFV-022", "MFL-004"}},
		{"cookie", "session", "MFV-046", []RuleID{"MFV-022", "MFL-004"}},
		{"bearer", "session", "MFV-046", []RuleID{"MFL-007"}},
	} {
		apps := "public: {route_prefix: /api}\nadmin: {route_prefix: /admin, auth_mode: " + tc.app + "}\n"
		src := baseManifest(auth(tc.mode), limits, apps)
		report := testReport(t, src, Options{})
		if got := diagCodes(report); !reflect.DeepEqual(got, []string{tc.cause}) {
			t.Errorf("%s/%s: got %v, want only %s", tc.mode, tc.app, got, tc.cause)
		}
		for _, id := range tc.targets {
			if by, _ := suppressedBy(report, id); !reflect.DeepEqual(by, []string{"superseded"}) {
				t.Errorf("%s/%s: %s suppression %v", tc.mode, tc.app, id, by)
			}
		}
	}
}
