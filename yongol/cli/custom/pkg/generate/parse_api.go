//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what parseAPI — oapi-codegen 출력(server.gen.go)에서 StrictServerInterface op와 응답 타입 이름을 읽는다
package generate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

// parseAPI reads the oapi-codegen output file and returns every method of
// StrictServerInterface (in source order) with its response types, so the
// bridges follow oapi-codegen's own names instead of re-deriving them.
func parseAPI(path string) ([]apiOp, error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var ops, types []string
	for _, ts := range typeSpecs(f) {
		types = append(types, ts.Name.Name)
		if it, ok := ts.Type.(*ast.InterfaceType); ok && ts.Name.Name == "StrictServerInterface" {
			ops = interfaceMethods(it)
		}
	}
	if ops == nil {
		return nil, fmt.Errorf("%s: no StrictServerInterface (oapi-codegen strict-server output expected)", path)
	}
	return opResponses(ops, types), nil
}
