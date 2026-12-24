//ff:func feature=asyncapi type=rule control=selection
//ff:what literalFits — 글자 값의 형이 스키마의 형에 맞는지(OATGV-006의 기준: 정수는 number에도, 형이 없거나 여럿이면 맞음, 문자열은 format까지). null은 null을 받는 형에만
package asyncapi

import (
	"slices"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func literalFits(a ast.DoArg, types []string, format any) bool {
	src, dst := literalType(a), onlyType(types)
	switch {
	case src == "" || len(types) == 0:
		return true
	case src == "null":
		return slices.Contains(types, "null")
	case dst == "" && len(types) > 1:
		return true
	case src == "string" && dst == "string":
		return literalFormat(a.Value, format)
	default:
		return src == dst || src == "integer" && dst == "number"
	}
}
