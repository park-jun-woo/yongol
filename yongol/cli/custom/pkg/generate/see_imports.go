//ff:func feature=generate type=util control=iteration dimension=1
//ff:what seeImports — 문서의 참조 별칭마다 백엔드 import 경로(seeImportPath가 아는 것만): tangdown GenerateOptions.Imports 값
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	tangast "github.com/tangine/tangcore/go/pkg/ast"
)

// seeImports maps every See alias whose logical path seeImportPath resolves
// to its Go import path in the generated backend (backend.module), so the
// imports do not depend on which go.mod tangdown gen finds above the
// document; the other aliases are relative TANGDOWN package paths that name no
// TANGDOWN package. app is the app's Go package name (appPkg).
func seeImports(sees []tangast.See, dir, module, app string, groups map[string][]*tangdown.Document) map[string]string {
	out := map[string]string{}
	for _, s := range sees {
		if p, ok := seeImportPath(s.Package, dir, module, app, groups); ok {
			out[s.Alias] = p
		}
	}
	return out
}
