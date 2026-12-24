//ff:func feature=generate type=util control=iteration dimension=1
//ff:what takeDefaultModules — go.mod 템플릿에서 기본 판(// default) require를 떼어 내 돌려준다
package generate

import "golang.org/x/mod/modfile"

// takeDefaultModules removes the requirements of mod whose line ends in the
// comment "// default" (templates/go.mod.tmpl) and returns them.
func takeDefaultModules(mod *modfile.File) ([]*modfile.Require, error) {
	var out []*modfile.Require
	for _, r := range mod.Require {
		if c := r.Syntax.Suffix; len(c) == 1 && c[0].Token == "// default" {
			out = append(out, &modfile.Require{Mod: r.Mod})
		}
	}
	for _, r := range out {
		if err := mod.DropRequire(r.Mod.Path); err != nil {
			return nil, err
		}
	}
	mod.Cleanup()
	return out, nil
}
