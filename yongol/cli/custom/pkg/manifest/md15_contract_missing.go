//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what md15ContractMissing — 복합에서 선언한 계약이 하나도 없는 app 폴더, 또는 어느 app에도 없는 선언된 계약(specs 폴더를 알 때만)
package manifest

import (
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md15ContractMissing finds, in a project declaring several contracts, an
// app folder that holds none of them and a declared contract no app holds.
// Only with the specs folder known (Options.Dir). A project with one
// contract keeps its own rule (OCP-001 for OpenCLI; OpenAPI may be absent).
func md15ContractMissing(in *input) []Finding {
	missing := func(found []string) bool {
		return manifestCase(policy.CheckingMFV077, map[string]any{"contracts": found, "directory": in.dir, "mixed": in.e.Mixed(), "extends": in.m.Extends})
	}
	var out []Finding
	held := map[string][]string{} // contract kind → apps holding it
	for _, app := range AppDirs(in.dir) {
		found := appContracts(filepath.Join(in.dir, app), in.e)
		if missing(found) {
			out = append(out, Finding{Path: "backend.controller", Message: "app " + quote(app) + " has none of the declared contracts (" + contractFiles(in.e) + ")"})
		}
		for _, kind := range found {
			held[kind] = append(held[kind], app)
		}
	}
	for _, c := range contracts {
		if in.e.Has(c.Kind) && missing(held[c.Kind]) {
			out = append(out, Finding{Path: "backend.controller", Message: "backend.controller declares " + c.Kind + ", but no app has <app>/" + c.File})
		}
	}
	return out
}
