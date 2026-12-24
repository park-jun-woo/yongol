//ff:func feature=generate type=generator control=sequence
//ff:what generateMainServe — cmd/main.go: 명령 없이 WebSocket 서버가 있는 프로젝트의 진입점(DB·세션·파일을 준비하고 internal/serve를 돌린다)
package generate

import "path/filepath"

// generateMainServe writes the entry point of a project without commands
// that has a WebSocket server: cmd/main.go runs internal/serve
// (generateServe), the package a command would run.
func generateMainServe(backend string, d mainData) error {
	return renderTemplate("main_serve.go.tmpl", filepath.Join(backend, "cmd", "main.go"), d)
}
