//ff:func feature=generate type=test control=sequence
//ff:what mainFor 시험 — 기본 포트·프록시 없음, 지정 포트·신뢰 프록시, app마다 라우트 그룹(접두사, 도메인이면 호스트 제한, 인증이 있고 역할이면 역할 제한)
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestMainFor(t *testing.T) {
	got := mainFor(&manifest.Manifest{}, "m", false, nil, nil, false, nil, nil)
	if got.LocalFileRoot != "" || got.Module != "m" || got.Port != manifest.DefaultHTTPPort || got.TrustedProxies != "[]string(nil)" || got.CORS != nil || got.DB || got.Queue || got.Hosts || len(got.Apps) != 0 {
		t.Errorf("defaults: %+v", got)
	}
	m := &manifest.Manifest{Backend: manifest.Backend{HTTP: &manifest.HTTP{Port: 9000, TrustedProxies: []string{"127.0.0.1/32"}}}}
	m.File = &manifest.FileBackend{Backend: "local", Local: &manifest.LocalFiles{Root: "uploads"}}
	a := &authData{}
	apps := []backendApp{
		{Pkg: "backoffice", Eff: manifest.EffectiveApp{RoutePrefix: "/admin", Domains: []string{"admin.example.com"}, Roles: []string{"admin"}}},
		{Pkg: "shop"},
	}
	got = mainFor(m, "m", true, a, []rateData{{"X", 1, "time.Second"}}, true, []subscribeData{{"t", "OnT", "ShopOnT"}}, apps)
	if got.LocalFileRoot != "uploads" || got.Port != 9000 || got.TrustedProxies != `[]string{"127.0.0.1/32"}` || !got.DB || got.Auth != a || len(got.RateLimits) != 1 || !got.Queue || len(got.Subscribes) != 1 {
		t.Errorf("set: %+v", got)
	}
	want := []mainApp{{Pkg: "backoffice", Prefix: "/admin", Hosts: `[]string{"admin.example.com"}`, Roles: `[]string{"admin"}`}, {Pkg: "shop"}}
	if !reflect.DeepEqual(got.Apps, want) || !got.Hosts {
		t.Errorf("apps: %+v, hosts %v", got.Apps, got.Hosts)
	}
	if got := mainFor(m, "m", false, nil, nil, false, nil, apps); got.Apps[0].Roles != "" {
		t.Errorf("roles without auth: %+v", got.Apps[0])
	}
}
