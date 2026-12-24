//ff:func feature=generate type=util control=iteration dimension=1
//ff:what keepDefaultModules — 기본 판(// default) 모듈 가운데 만든 코드가 가져오고 custom/go.mod가 정하지 않은 것만 go.mod에 남긴다
package generate

import (
	"slices"

	"golang.org/x/mod/modfile"
)

// keepDefaultModules adds to mod the defaults that a Go file below backend
// imports, unless mod already requires or replaces the module: unlike the
// other pins, a default gives way to what custom/go.mod says. A module nothing
// imports is left out, so it cannot raise the version of another one.
func keepDefaultModules(mod *modfile.File, backend string, defaults []*modfile.Require) error {
	imports, err := importsBelow(backend)
	if err != nil {
		return err
	}
	for _, d := range defaults {
		path := d.Mod.Path
		if !importsModule(imports, path) ||
			slices.ContainsFunc(mod.Require, func(r *modfile.Require) bool { return r.Mod.Path == path }) ||
			slices.ContainsFunc(mod.Replace, func(r *modfile.Replace) bool { return r.Old.Path == path }) {
			continue
		}
		if err := mod.AddRequire(path, d.Mod.Version); err != nil {
			return err
		}
	}
	return nil
}
