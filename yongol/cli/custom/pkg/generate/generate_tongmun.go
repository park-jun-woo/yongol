//ff:func feature=generate type=generator control=sequence
//ff:what generateTongmun — internal/middleware의 통문 헤더 인증(tongmun.go)과 그것이 쓰는 strict 형(backend.auth.type이 tongmun일 때만)
package generate

import "path/filepath"

// generateTongmun writes internal/middleware/tongmun.go, the check of the
// headers Tongmun sets, and strict.go, whose types it has. It writes nothing
// without d.
func generateTongmun(backend string, d *tongmunData) error {
	if d == nil {
		return nil
	}
	dir := filepath.Join(backend, "internal", "middleware")
	if err := renderTemplate("strict.go.tmpl", filepath.Join(dir, "strict.go"), nil); err != nil {
		return err
	}
	return renderTemplate("tongmun.go.tmpl", filepath.Join(dir, "tongmun.go"), d)
}
