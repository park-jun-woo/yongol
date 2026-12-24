//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what graph.except — 쿠키 전송·MFA·추적 여부에 따라 공유 면제 사유와 진단을 검증한다
package manifest

import (
	"reflect"
	"testing"
)

func TestGraphExcept(t *testing.T) {
	limits := "  http:\n    trusted_proxies: [\"10.0.0.0/8\"]\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n"
	auth := func(mode string) string {
		return "  auth:\n    type: jwt\n    mode: " + mode + "\n    user_table: users\n    claims: {ID: id:int64}\n    csrf: {enabled: false}\n"
	}
	r := testReport(t, baseManifest(auth("cookie"), limits, ""), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-022"}) || r.Generable {
		t.Fatalf("cookie: %v generable %v, want [MFV-022] blocking", got, r.Generable)
	}
	r = testReport(t, baseManifest(auth("bearer"), limits, ""), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFL-007"}) || !r.Generable {
		t.Fatalf("bearer: %v generable %v, want [MFL-007] not blocking", got, r.Generable)
	}
	if by, _ := suppressedBy(r, "MFV-022"); !reflect.DeepEqual(by, []string{"except X-NO-COOKIE"}) {
		t.Errorf("MFV-022 suppressed by %v, want [except X-NO-COOKIE]", by)
	}
	apps := "public: {route_prefix: /api}\nadmin: {route_prefix: /admin, auth_mode: cookie}\n"
	r = testReport(t, baseManifest(auth("bearer"), limits, apps), Options{})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-022"}) {
		t.Fatalf("bearer backend + cookie app (R-9): %v, want [MFV-022]", got)
	}

	bearer := auth("bearer") + "    cookie: {access_name: sid}\n"
	r = testReport(t, baseManifest(bearer, limits, ""), Options{})
	if by, _ := suppressedBy(r, "MFL-004"); !reflect.DeepEqual(by, []string{"except X-NO-COOKIE"}) {
		t.Errorf("bearer cookie prefix suppression = %v", by)
	}

	// Keep the invalid fields identical while switching the two features.
	check := func(mfaEnabled, traceEnabled string) Report {
		mfa := `    mfa:
      enabled: ` + mfaEnabled + `
      encrypt_key_env: bad-key
      encrypt_key_previous_env: bad-key
      pending_ttl: 20m
      setup_ttl: invalid
      max_attempts: -1
      required_roles: [guest]
`
		trace := "  observability:\n    tracing: {enabled: " + traceEnabled + ", exporter: invalid, sample_rate: 2}\n"
		return testReport(t, baseManifest(auth("bearer")+mfa, limits+trace, ""), Options{})
	}
	mfaOnly, traceOnly := check("true", "false"), check("false", "true")
	assertSwitch := func(off, on Report, reason string, ids ...RuleID) {
		t.Helper()
		for _, id := range ids {
			if by, _ := suppressedBy(off, id); !reflect.DeepEqual(by, []string{"except " + reason}) || oneOf(string(id), diagCodes(off)...) {
				t.Errorf("%s disabled: suppression %v, diagnostics %v", id, by, diagCodes(off))
			}
			if !oneOf(string(id), diagCodes(on)...) {
				t.Errorf("%s enabled: missing from %v", id, diagCodes(on))
			}
		}

	}
	assertSwitch(traceOnly, mfaOnly, "X-MFA-OFF", "MFV-028", "MFV-029", "MFV-030", "MFV-031", "MFV-032", "MFL-009", "MFL-010")
	assertSwitch(mfaOnly, traceOnly, "X-TRACE-OFF", "MFV-041", "MFV-042")
}
