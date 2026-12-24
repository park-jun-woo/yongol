//ff:func feature=manifest type=test control=sequence
//ff:what Resolve — auth 없음·기본값 전체(표시 이름, 언어, 메트릭, 포트, 데이터베이스, app). 프런트엔드는 enabled: false일 때만 꺼진다
package manifest

import "testing"

func TestResolve(t *testing.T) {
	e := Resolve(&Manifest{})
	if e.Lang != "go" || e.Framework != "gin" || e.CORS || !e.Frontend || e.FrontendStore != "localStorage" {
		t.Errorf("stack defaults: %+v", e)
	}
	if !e.Metrics || e.MetricsPath != "/metrics" || e.Tracing || e.HTTPPort != 8080 {
		t.Errorf("observability/http defaults: %+v", e)
	}
	if e.AuthMode != "" || e.SecretEnv != "" || e.SameSite != "" || e.CSRF || e.MFA || e.Tokens != nil || e.Transports != nil || e.MFAClaims != (MFAClaims{}) {
		t.Errorf("without auth the auth values are empty: %+v", e)
	}
	if len(e.Apps) != 0 {
		t.Errorf("apps without blocks: %+v", e.Apps)
	}
	if a := e.App("web"); a.Name != "web" || a.RoutePrefix != "" || a.AuthMode != "" || a.CORS != nil || a.Domains != nil {
		t.Errorf("app without a block: %+v", a)
	}
	if e.Title != "" {
		t.Errorf("title without metadata: %q", e.Title)
	}
	if got := Resolve(&Manifest{Metadata: Metadata{Name: "shop"}}).Title; got != "shop" {
		t.Errorf("title falls back to metadata.name: %q", got)
	}
	if got := Resolve(&Manifest{Metadata: Metadata{Name: "shop", Title: "Acme Shop"}}).Title; got != "Acme Shop" {
		t.Errorf("declared title: %q", got)
	}
	off, on := false, true
	if Resolve(&Manifest{Frontend: &Frontend{Enabled: &off, Lang: "typescript"}}).Frontend || !Resolve(&Manifest{Frontend: &Frontend{Enabled: &on}}).Frontend {
		t.Error("frontend is off only with enabled: false")
	}
	m := &Manifest{Backend: Backend{HTTP: &HTTP{}}}
	if got := Resolve(m).HTTPPort; got != 8080 {
		t.Errorf("http.port 0 = %d, want 8080", got)
	}
}
