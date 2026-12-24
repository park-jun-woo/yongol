//ff:func feature=generate type=util control=iteration dimension=1
//ff:what interfaceMethods — 인터페이스 타입의 메서드 이름(소스 순서)
package generate

import "go/ast"

// interfaceMethods returns the method names of an interface type in source
// order (embedded interfaces are skipped).
func interfaceMethods(it *ast.InterfaceType) []string {
	names := []string{}
	for _, m := range it.Methods.List {
		for _, n := range m.Names {
			names = append(names, n.Name)
		}
	}
	return names
}
