//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateClients — WebSocket 클라이언트인 app의 internal/async와 받은 메시지를 업무로 보내는 internal/service. 연결은 만들지 않는다. 그런 app이 없으면 아무것도 쓰지 않는다
package generate

import "path/filepath"

// generateClients writes what the WebSocket clients apps generate:
// internal/async (generateAsync), and into internal/service the bridge of
// every receive operation and clients.go, which hands them to
// internal/async. served says that the project has servers, whose
// generateServer writes the rest of internal/service.
func generateClients(backend, module string, apps []backendApp, served bool) error {
	if len(apps) == 0 {
		return nil
	}
	dir := filepath.Join(backend, "internal", "service")
	data := clientsData{Module: module}
	for _, a := range apps {
		data.Apps = append(data.Apps, clientFor(a))
	}
	if err := renderTemplate("clients.go.tmpl", filepath.Join(dir, "clients.go"), data); err != nil {
		return err
	}
	if err := generateAsync(backend, module, apps); err != nil {
		return err
	}
	if served {
		return nil
	}
	if err := renderTemplate("service_client.go.tmpl", filepath.Join(dir, "server.go"), nil); err != nil {
		return err
	}
	return generateReceives(backend, module, apps)
}
