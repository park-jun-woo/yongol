//ff:func feature=generate type=generator control=sequence
//ff:what generateMain — cmd/main.go와 요청 검증: 서버만 있는 프로젝트의 진입점
package generate

import "path/filepath"

// generateMain writes the entry point of a project without commands:
// cmd/main.go runs the server.
func generateMain(backend string, d mainData) error {
	dir := filepath.Join(backend, "cmd")
	if err := renderTemplate("validate_request.go.tmpl", filepath.Join(dir, "validate_request.go"), "main"); err != nil {
		return err
	}
	return renderTemplate("main.go.tmpl", filepath.Join(dir, "main.go"), d)
}
