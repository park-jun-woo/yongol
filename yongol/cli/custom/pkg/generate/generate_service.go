//ff:func feature=generate type=generator control=iteration dimension=2
//ff:what generateService — internal/service: Server·맥락 도우미, app마다 op 다리 메서드 파일과 구독 처리기 파일
package generate

import (
	"path/filepath"
	"strings"
)

// generateService writes internal/service: server.go (Server, the TANGDOWN
// context, error and response conversion) once, and for every app one
// file per operation with its bridge method (importing the app's api
// package; operationIds are unique across apps) and one file per topic
// subscription with its handler method (generateHandlers). One Server
// implements the StrictServerInterface of every app. Each app's flows map
// its operation and handle names to their generated flow.
func generateService(backend, module string, apps []backendApp) error {
	dir := filepath.Join(backend, "internal", "service")
	if err := renderTemplate("server.go.tmpl", filepath.Join(dir, "server.go"), struct{ Module string }{module}); err != nil {
		return err
	}
	for _, a := range apps {
		for _, op := range a.Ops {
			var flow *flowRef
			if f, ok := a.Flows[op.Name]; ok {
				flow = &f
			}
			if err := renderTemplate("op.go.tmpl", filepath.Join(dir, "op_"+strings.ToLower(op.Name)+".go"), bridgeFor(module, a.Pkg, op, flow)); err != nil {
				return err
			}
		}
		if err := generateHandlers(dir, module, a.Flows, a.Subs); err != nil {
			return err
		}
	}
	return nil
}
