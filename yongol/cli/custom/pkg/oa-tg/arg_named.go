//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what argNamed — do 인자 가운데 그 이름의 것(없으면 거짓)
package oatg

import "github.com/tangine/tangcore/go/pkg/ast"

// argNamed returns the argument of args called name, false when none is.
func argNamed(args []ast.DoArg, name string) (ast.DoArg, bool) {
	for _, a := range args {
		if a.Name == name {
			return a, true
		}
	}
	return ast.DoArg{}, false
}
