//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what seePackage — tangdown:참조에서 별칭이 가리키는 패키지 경로(없으면 "")
package oatg

import "github.com/tangine/tangcore/go/pkg/ast"

// seePackage returns the package path the tangdown:참조 line of alias names
// in d, "" when d declares no such alias.
func seePackage(d *ast.Document, alias string) string {
	for _, s := range d.Sees {
		if s.Alias == alias {
			return s.Package
		}
	}
	return ""
}
