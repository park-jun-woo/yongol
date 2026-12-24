//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAsync — internal/async(공용 런타임)와 app마다 internal/async/<app>(메시지 선언, send do, 서버면 Hub, 클라이언트면 Frames)를 쓴다. ws·wss 문서가 없으면 아무것도 쓰지 않는다
package generate

import "path/filepath"

// generateAsync writes the messages of the apps with an AsyncAPI document
// of ws or wss, which are all servers or all clients
// (manifest.Manifest.AsyncClients): internal/async, the runtime they share, and
// internal/async/<pkg> per app, its declared messages, its Hub (a server)
// or its Frames (a client) and one do per send operation (the TANGDOWN reference yongol/async). Neither imports
// the operations: the flows internal/service runs import them. They need
// internal/convert.
func generateAsync(backend, module string, apps []backendApp) error {
	apps = messageApps(apps)
	if len(apps) == 0 {
		return nil
	}
	dir := filepath.Join(backend, "internal", "async")
	if err := generateAsyncRuntime(dir, module, apps[0].dials()); err != nil {
		return err
	}
	for _, a := range apps {
		if err := renderTemplate("async_app.go.tmpl", filepath.Join(dir, a.Pkg, a.Pkg+".go"), asyncFor(module, a)); err != nil {
			return err
		}
	}
	return nil
}
