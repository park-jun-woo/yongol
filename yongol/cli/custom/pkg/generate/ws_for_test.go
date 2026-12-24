//ff:func feature=generate type=test control=iteration dimension=1
//ff:what wsFor 시험 — app들의 인증 대안에 따른 클라이언트 인증서 요구 방식, API 키 헤더, 경로·프레임 상한, 빠진 backend.ws·backend.auth·api_key는 오류
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestWSFor(t *testing.T) {
	cert, token := asyncapi.SecurityScheme{Type: "X509"}, asyncapi.SecurityScheme{Type: "http", Scheme: "bearer"}
	key := asyncapi.SecurityScheme{Type: "httpApiKey", Name: "X-API-Key"}
	app := func(security ...asyncapi.SecurityScheme) backendApp {
		doc := &asyncapi.Document{Role: asyncapi.RoleServer, Servers: []asyncapi.Server{{Security: security}}, Channels: []*asyncapi.Channel{{Address: "/ws"}}}
		return backendApp{Name: "a", Pkg: "a", App: &yongol.App{AsyncAPI: doc}, Eff: manifest.EffectiveApp{RoutePrefix: "/a/"}}
	}
	m := &manifest.Manifest{Backend: manifest.Backend{
		Auth: &manifest.Auth{APIKey: &manifest.APIKey{}}, HTTP: &manifest.HTTP{BodyLimit: "2KiB"},
		WS: &manifest.WS{Port: 8443, TLS: &manifest.TLS{CertEnv: "C", KeyEnv: "K", ClientCAEnv: "A"}},
	}}
	const must, given = "RequireAndVerifyClientCert", "VerifyClientCertIfGiven"
	for name, tc := range map[string]struct {
		apps []backendApp
		want string
	}{
		"only X509":                  {[]backendApp{app(cert), app(cert)}, must},
		"X509 or a token":            {[]backendApp{app(cert, token)}, given},
		"X509 or a key":              {[]backendApp{app(cert, key)}, given},
		"X509 here, a token there":   {[]backendApp{app(cert), app(token)}, given},
		"X509 here, public there":    {[]backendApp{app(cert), app()}, given},
		"client_ca_env without X509": {[]backendApp{app(token), app()}, must},
	} {
		d, err := wsFor(m, tc.apps)
		if err != nil || d.TLS.ClientAuth != tc.want {
			t.Errorf("%s: %+v, %v, want %s", name, d, err, tc.want)
			continue
		}
		if d.Port != 8443 || d.Limit != 2048 || d.Apps[0].Channels[0].Path != "/a/ws" {
			t.Errorf("%s: %+v", name, d)
		}
	}
	if d, err := wsFor(m, nil); d != nil || err != nil {
		t.Errorf("no apps: %+v, %v", d, err)
	}
	m.Backend.WS.TLS.ClientCAEnv = ""
	if d, _ := wsFor(m, []backendApp{app(token)}); d.TLS.ClientAuth != "NoClientCert" {
		t.Errorf("no client_ca_env: %+v", d.TLS)
	}
	if d, err := wsFor(m, []backendApp{app(token, key)}); err != nil || d.Apps[0].Keys != `[]string{"X-API-Key"}` {
		t.Errorf("a key: %+v, %v", d, err)
	}
	m.Backend.Auth.APIKey = nil
	if _, err := wsFor(m, []backendApp{app(key)}); err == nil {
		t.Error("a key without backend.auth.api_key: want an error")
	}
	m.Backend.Auth = nil
	if _, err := wsFor(m, []backendApp{app(token)}); err == nil {
		t.Error("a token without backend.auth: want an error")
	}
	m.Backend.WS = nil
	if _, err := wsFor(m, []backendApp{app()}); err == nil {
		t.Error("no backend.ws: want an error")
	}
}
