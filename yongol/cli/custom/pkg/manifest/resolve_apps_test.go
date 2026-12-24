//ff:func feature=manifest type=test control=sequence
//ff:what resolveApps·Effective.App — 블록을 적은 app은 auth_mode·cors를 상속하거나 재정의, 블록 없는 app 폴더는 루트 값
package manifest

import "testing"

func TestResolveApps(t *testing.T) {
	cors := &CORS{Enabled: ptrBool(true)}
	m := &Manifest{Backend: Backend{CORS: cors}}
	if got := resolveApps(m, ModeCookie); len(got) != 0 {
		t.Errorf("no blocks: %+v", got)
	}
	own := &CORS{AllowOrigins: []string{"https://a"}}
	m.Apps = map[string]*App{
		"admin":  {RoutePrefix: "/admin", AuthMode: ModeBearer, CORS: own, Domains: []string{"admin.example.com"}},
		"public": {},
		"empty":  nil,
	}
	got := resolveApps(m, ModeCookie)
	if len(got) != 3 {
		t.Fatalf("apps: %+v", got)
	}
	a := got["admin"]
	if a.Name != "admin" || a.RoutePrefix != "/admin" || a.AuthMode != ModeBearer || a.CORS != own || len(a.Domains) != 1 {
		t.Errorf("admin overrides: %+v", a)
	}
	if p := got["public"]; p.AuthMode != ModeCookie || p.CORS != cors || p.Domains != nil {
		t.Errorf("public must inherit auth_mode and cors: %+v", p)
	}
	if e := got["empty"]; e.Name != "empty" || e.AuthMode != ModeCookie || e.CORS != cors {
		t.Errorf("nil block inherits: %+v", e)
	}
	if got := resolveApps(m, ""); got["public"].AuthMode != "" {
		t.Errorf("without auth the inherited mode is empty: %+v", got["public"])
	}
}

func TestEffectiveApp(t *testing.T) {
	cors := &CORS{Enabled: ptrBool(true)}
	m := &Manifest{
		Backend: Backend{Auth: &Auth{Type: "jwt", Mode: ModeCookie}, CORS: cors},
		Apps:    map[string]*App{"admin": {AuthMode: ModeBearer, RoutePrefix: "/admin"}},
	}
	e := Resolve(m)
	if a := e.App("admin"); a.AuthMode != ModeBearer || a.RoutePrefix != "/admin" || a.CORS != cors {
		t.Errorf("declared: %+v", a)
	}
	if w := e.App("web"); w.Name != "web" || w.AuthMode != ModeCookie || w.RoutePrefix != "" || w.CORS != cors || w.Domains != nil {
		t.Errorf("folder without a block takes the root values: %+v", w)
	}
	if len(e.Transports) != 2 || e.Transports[0].Path != "backend.auth.mode" || e.Transports[1].Path != "admin.auth_mode" || e.Transports[1].Mode != ModeBearer {
		t.Errorf("transports (backend, then app blocks in name order): %+v", e.Transports)
	}
}

func TestResolveFeaturesPath(t *testing.T) {
	if e := Resolve(&Manifest{}); e.Features != "features.yaml" {
		t.Errorf("default features: %q", e.Features)
	}
	if e := Resolve(&Manifest{Features: "features/"}); e.Features != "features/" {
		t.Errorf("declared features: %q", e.Features)
	}
}
