//ff:func feature=generate type=util control=iteration dimension=1
//ff:what queriesMethods — 파일 하나에서 *Queries 리시버의 공개 메서드 이름(WithTx 제외)
package generate

import "go/ast"

// queriesMethods returns the exported methods of *Queries declared in f,
// except WithTx.
func queriesMethods(f *ast.File) []string {
	var names []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if ok && fn.Recv != nil && fn.Name.IsExported() && fn.Name.Name != "WithTx" && onQueries(fn.Recv.List[0].Type) {
			names = append(names, fn.Name.Name)
		}
	}
	return names
}
