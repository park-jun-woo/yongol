//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what mismatched — 갈래가 값의 종류부터 어긋났는가(값 바로 아래 enum 불일치, 또는 안쪽 대안이 통째로 불일치)
package asyncapi

import (
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// mismatched reports whether a branch of e fails on what tells the kinds
// apart: an enum on a direct key of the value (type: http), or a nested
// alternative none of whose branches fits.
func mismatched(e *jsonschema.ValidationError, ls []*jsonschema.ValidationError) bool {
	for _, l := range ls {
		_, enum := l.ErrorKind.(*kind.Enum)
		_, nested := l.ErrorKind.(*kind.OneOf)
		if nested || enum && len(l.InstanceLocation) == len(e.InstanceLocation)+1 {
			return true
		}
	}
	return false
}
