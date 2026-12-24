//ff:func feature=generate type=generator control=sequence
//ff:what generateServe — internal/serve: 명령이 띄우는 서버(TANGDOWN 참조 yongol/serve의 Run과 그 수명 주기, HTTP 서버 조립, 요청 검증, WebSocket 서버와 접속 인증, TLS). 있는 리스너의 것만
package generate

import "path/filepath"

// generateServe writes internal/serve, the reference yongol/serve:
// serve.go (Funcs, Init, Run and its lifecycle); with an HTTP server,
// http.go and validate_request.go; with a WebSocket server, ws.go; tls.go
// when a listener speaks TLS. The assembly comes from the same template
// parts as cmd/main.go (server_parts.go.tmpl).
func generateServe(backend string, d mainData) error {
	dir := filepath.Join(backend, "internal", "serve")
	if err := renderTemplate("serve.go.tmpl", filepath.Join(dir, "serve.go"), d); err != nil {
		return err
	}
	if d.WS != nil {
		if err := renderTemplate("serve_ws.go.tmpl", filepath.Join(dir, "ws.go"), d); err != nil {
			return err
		}
	}
	if d.UsesTLS() {
		if err := renderTemplate("serve_tls.go.tmpl", filepath.Join(dir, "tls.go"), d); err != nil {
			return err
		}
	}
	if len(d.Apps) == 0 {
		return nil
	}
	if err := renderTemplate("serve_http.go.tmpl", filepath.Join(dir, "http.go"), d); err != nil {
		return err
	}
	return renderTemplate("validate_request.go.tmpl", filepath.Join(dir, "validate_request.go"), "serve")
}
