//ff:func feature=manifest type=test control=sequence
//ff:what Parse — 예제 manifest가 진단 없이 읽히고 값(정수·실수·불·클레임·목록·맵)이 제자리에 들어간다
package manifest

import (
	"testing"
)

func TestParse(t *testing.T) {
	m := mustParse(t, fullManifest()).Manifest
	if m.APIVersion != "yongol/v1" || m.Kind != "Project" || m.Metadata.Name != "myapp" || m.Backend.Lang != "go" {
		t.Errorf("top-level values: %+v", m)
	}
	h := m.Backend.HTTP
	if h == nil || h.Port != 8080 || len(h.TrustedProxies) != 2 || h.TrustedProxies[1] != "::1/128" {
		t.Fatalf("backend.http: %+v", h)
	}
	if rl := m.Backend.RateLimit["Login"]; rl == nil || rl.Rate != 5 || rl.Period != "1m" {
		t.Errorf("rate_limit.Login: %+v", rl)
	}
	a := m.Backend.Auth
	if a == nil || a.Claims["ID"] != (Claim{Key: "id", Type: "int64"}) || a.Claims["Email"] != (Claim{Key: "email", Type: "string"}) {
		t.Fatalf("auth claims: %+v", a)
	}
	if a.UserTable != "users" || a.AccessTokenTTL != "15m" || a.SecretEnv != "JWT_SECRET" {
		t.Errorf("auth: %+v", a)
	}
	b := m.Backend.Observability.Metrics.Buckets
	if len(b) != 3 || b[0] != 0.1 || b[1] != 1 || b[2] != 5 {
		t.Errorf("buckets: %v", b)
	}
	tr := m.Backend.Observability.Tracing
	if tr.Enabled == nil || !*tr.Enabled || tr.SampleRate == nil || *tr.SampleRate != 0.5 || tr.WrapCalls != nil {
		t.Errorf("tracing: %+v", tr)
	}
	if m.Frontend == nil || m.Frontend.Lang != "typescript" || m.Frontend.Enabled != nil || m.Deploy != nil {
		t.Errorf("frontend/deploy: %+v %+v", m.Frontend, m.Deploy)
	}
	if a := m.Apps["admin"]; a == nil || a.RoutePrefix != "/admin" || len(a.Domains) != 1 || a.Domains[0] != "admin.example.com" {
		t.Errorf("admin: %+v", a)
	}
}
