//ff:func feature=generate type=generator control=sequence
//ff:what generateServer — 서버가 쓰는 internal/service·internal/middleware를 쓰고 진입점(cmd/main.go 또는 internal/serve)에 넣을 값을 돌려준다
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// generateServer writes what the servers run, internal/service (the
// operations and the topic handlers of every app of apps) and
// internal/middleware, and returns the values of the code that starts
// them. serves says that a command starts them (manifest
// Effective.Serves): then no package they start from imports
// internal/service, because a flow it imports calls internal/serve.
func generateServer(backend, module string, m *manifest.Manifest, apps []backendApp, db, serves bool) (mainData, error) {
	if err := generateService(backend, module, apps); err != nil {
		return mainData{}, err
	}
	docs, subs, queue := appTotals(apps)
	auth := authFor(m, docs, module)
	if auth != nil {
		auth.Detached = serves
	}
	limits, err := rateLimitsFor(m.Backend.RateLimit)
	if err != nil {
		return mainData{}, err
	}
	d := mainFor(m, module, db, auth, limits, queue, subs, httpApps(apps))
	return d, generateMiddleware(backend, module, auth, limits, d.Hosts)
}
