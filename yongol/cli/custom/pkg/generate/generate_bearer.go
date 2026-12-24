//ff:func feature=generate type=generator control=sequence
//ff:what generateBearer — internal/middleware/bearer.go: WebSocket 접속 요청의 토큰 확인(인증과 ws 리스너가 둘 다 있을 때만)
package generate

import "path/filepath"

// generateBearer writes internal/middleware/bearer.go, the token and role
// checks of a WebSocket connection request, beside the auth.go they share
// (generateMiddleware). It writes nothing without auth or a WebSocket
// listener.
func generateBearer(backend string, auth *authData, ws *wsData) error {
	if auth == nil || ws == nil {
		return nil
	}
	return renderTemplate("bearer.go.tmpl", filepath.Join(backend, "internal", "middleware", "bearer.go"), auth)
}
