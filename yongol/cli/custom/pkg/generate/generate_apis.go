//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAPIs — app마다 oapi-codegen으로 internal/api/<app 패키지>를 쓰고 그 StrictServerInterface op를 읽어 둔다
package generate

import "path/filepath"

// generateAPIs runs oapi-codegen for every app of apps on its
// <app>/api/openapi.yaml into internal/api/<pkg> (package <pkg>) of
// backend, and keeps the operations of its StrictServerInterface in Ops.
// An app without an OpenAPI document is left out.
func generateAPIs(apps []backendApp, backend string) error {
	for i := range apps {
		a := &apps[i]
		if !a.hasAPI() {
			continue
		}
		dir := filepath.Join(backend, "internal", "api", a.Pkg)
		if err := OpenAPI(a.App.OpenAPI.File, dir, a.Pkg); err != nil {
			return err
		}
		ops, err := parseAPI(filepath.Join(dir, "server.gen.go"))
		if err != nil {
			return err
		}
		a.Ops = ops
	}
	return nil
}
