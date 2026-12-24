//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what literalItems — 객체나 배열로 적은 값의 JSON 값. 항목 하나라도 글자가 아니면 거짓
package asyncapi

import "github.com/tangine/tangcore/go/pkg/ast"

func literalItems(a ast.DoArg) (any, bool) {
	object, list := map[string]any{}, []any{}
	for _, item := range a.Items {
		v, ok := literalJSON(item)
		if !ok {
			return nil, false
		}
		object[item.Name] = v
		list = append(list, v)
	}
	if a.Kind == ast.ArrayArg {
		return list, true
	}
	return object, true
}
