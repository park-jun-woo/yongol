//ff:func feature=manifest type=rule control=sequence
//ff:what mh04BackendModule — backend.module의 Go import 경로를 검사한다
package manifest

import (
	"strings"

	"golang.org/x/mod/module"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh04BackendModule checks the import path of backend.module.
func mh04BackendModule(in *input) []Finding {
	if module.CheckImportPath(in.m.Backend.Module) == nil && !manifestCase(policy.CheckingMFV004, map[string]any{"module": strings.TrimSpace(in.m.Backend.Module)}) {
		return nil
	}
	return []Finding{{Path: "backend.module", Message: "backend.module is empty or invalid; it must be the Go module path"}}
}
