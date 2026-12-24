//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what leaves — 검증 오류 나무에서 고칠 곳을 가리키는 잎만. oneOf·anyOf는 의도한 갈래 하나로 좁힌다
package asyncapi

import (
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// leaves flattens a validation error to the failures worth reporting. The
// AsyncAPI schema offers "$ref or object" almost everywhere and nine kinds
// of security scheme, so an alternative reports only the branch the author
// most likely meant (closestBranch).
func leaves(e *jsonschema.ValidationError) []*jsonschema.ValidationError {
	if len(e.Causes) == 0 {
		return []*jsonschema.ValidationError{e}
	}
	var branches [][]*jsonschema.ValidationError
	var all []*jsonschema.ValidationError
	for _, c := range e.Causes {
		ls := leaves(c)
		branches = append(branches, ls)
		all = append(all, ls...)
	}
	_, one := e.ErrorKind.(*kind.OneOf)
	_, some := e.ErrorKind.(*kind.AnyOf)
	if one || some {
		return closestBranch(e, branches)
	}
	return all
}
