//ff:func feature=generate type=util control=iteration dimension=1
//ff:what mainFor — 생성 main의 값: 모듈, DB 여부, 인증, CORS, 요청 제한, 기본 포트, 신뢰 프록시, HTTP TLS, 큐, app 라우트 그룹(접두사·호스트·역할)
package generate

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// mainFor collects the values of the generated main from the manifest: the
// resolved port, backend.http.trusted_proxies (a Go expression, env
// BACKEND_HTTP_TRUSTED_PROXIES overrides it at run time), the TLS of the
// HTTP listener (client_ca_env asks every client for a certificate) and CORS; queue
// and subs say whether the queue runs and what it delivers to. Every app
// of apps gets a route group: its route prefix, its domains as the host
// check, and its roles as the roles check — only with auth, since without
// it no request is signed in.
func mainFor(m *manifest.Manifest, module string, db bool, auth *authData, limits []rateData, queue bool, subs []subscribeData, apps []backendApp) mainData {
	var proxies []string
	var tls *tlsData
	if m.Backend.HTTP != nil {
		proxies = m.Backend.HTTP.TrustedProxies
		tls = tlsFor(m.Backend.HTTP.TLS, "RequireAndVerifyClientCert")
	}
	d := mainData{
		Policy:         policyFor(m),
		MemorySession:  m.Session != nil && m.Session.Backend == "memory",
		Module:         module,
		DB:             db,
		Auth:           auth,
		CORS:           corsFor(m),
		RateLimits:     limits,
		Port:           manifest.Resolve(m).HTTPPort,
		TrustedProxies: fmt.Sprintf("%#v", proxies),
		Queue:          queue,
		Subscribes:     subs,
		TLS:            tls,
	}
	if f := m.File; f != nil && f.Backend == "local" {
		d.LocalFileRoot = "."
		if f.Local != nil && f.Local.Root != "" {
			d.LocalFileRoot = f.Local.Root
		}
	}
	for _, a := range apps {
		g := mainApp{Pkg: a.Pkg, Prefix: a.Eff.RoutePrefix}
		if len(a.Eff.Domains) > 0 {
			g.Hosts, d.Hosts = fmt.Sprintf("%#v", a.Eff.Domains), true
		}
		if len(a.Eff.Roles) > 0 && auth != nil {
			g.Roles = fmt.Sprintf("%#v", a.Eff.Roles)
		}
		d.Apps = append(d.Apps, g)
	}
	return d
}
