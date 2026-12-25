//ff:func feature=generate type=generator control=sequence
//ff:what generateServer — 서버가 쓰는 internal/service·internal/middleware·internal/async를 쓰고 진입점(cmd/main.go 또는 internal/serve)에 넣을 값을 돌려준다
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// generateServer writes what the servers run, internal/service (the
// operations, the topic handlers and the message handlers of every app of
// apps), internal/middleware and, for the WebSocket server, internal/async,
// and returns the values of the code that starts them. packaged says that
// this code is the package internal/serve: then no package it starts from
// imports internal/service, because a flow that one imports may call
// internal/serve.
func generateServer(backend, module string, m *manifest.Manifest, apps []backendApp, db, packaged bool) (mainData, error) {
	if err := generateService(backend, module, apps); err != nil {
		return mainData{}, err
	}
	if err := generateOIDC(backend, m); err != nil {
		return mainData{}, err
	}
	if err := generateReceives(backend, module, apps); err != nil {
		return mainData{}, err
	}
	sockets := wsApps(apps)
	if len(sockets) > 0 {
		if err := generateAsync(backend, module, sockets); err != nil {
			return mainData{}, err
		}
	}
	docs, subs, queue := appTotals(apps)
	auth := authFor(m, docs, module)
	if auth != nil {
		auth.Detached = packaged
		keys, err := apiKeyFor(m, apps, module)
		if err != nil {
			return mainData{}, err
		}
		auth.APIKey, auth.OwnKeys = keys, keys != nil && keys.Query == ""
		if err := generateAPIKey(backend, auth.APIKey); err != nil {
			return mainData{}, err
		}
	}
	limits, err := rateLimitsFor(m.Backend.RateLimit)
	if err != nil {
		return mainData{}, err
	}
	d := mainFor(m, module, db, auth, limits, queue, subs, httpApps(apps))
	d.Tongmun = tongmunFor(m, docs)
	if err := generateTongmun(backend, d.Tongmun); err != nil {
		return mainData{}, err
	}
	if d.WS, err = wsFor(m, sockets); err != nil {
		return mainData{}, err
	}
	if err := generateBearer(backend, auth, d.WS); err != nil {
		return mainData{}, err
	}
	return d, generateMiddleware(backend, module, auth, limits, d.Hosts || d.WS != nil && d.WS.Hosts)
}
