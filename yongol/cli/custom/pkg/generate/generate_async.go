//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAsync — internal/async(WebSocket 공용 런타임)와 app마다 internal/async/<app>(메시지 선언, Hub, send do)를 쓴다. ws 서버 문서가 없으면 아무것도 쓰지 않는다
package generate

import "path/filepath"

// generateAsync writes the WebSocket side of the apps with an AsyncAPI
// server document: internal/async, the runtime they share, and
// internal/async/<pkg> per app, its declared messages, its Hub and one do
// per send operation (the TANGDOWN reference yongol/async). Neither imports
// the operations: the flows internal/service runs import them. They need
// internal/convert.
func generateAsync(backend, module string, apps []backendApp) error {
	apps = wsApps(apps)
	if len(apps) == 0 {
		return nil
	}
	dir := filepath.Join(backend, "internal", "async")
	if err := generateAsyncRuntime(dir, module); err != nil {
		return err
	}
	for _, a := range apps {
		if err := renderTemplate("async_app.go.tmpl", filepath.Join(dir, a.Pkg, a.Pkg+".go"), asyncFor(module, a)); err != nil {
			return err
		}
	}
	return nil
}
