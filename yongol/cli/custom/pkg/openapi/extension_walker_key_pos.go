//ff:func feature=openapi type=parser control=sequence
//ff:what extensionWalker.keyPos — 요소 안 키의 위치(없으면 요소 위치, 그것도 없으면 파일)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// keyPos returns the position of key inside the element whose origin is
// o, falling back to the element, then to the file.
func (w *extensionWalker) keyPos(o *openapi3.Origin, key string) diagnostic.Pos {
	if o == nil {
		return diagnostic.Pos{File: w.path}
	}
	if loc, ok := o.Fields.Lookup(key); ok {
		return PosOf(&loc)
	}
	if o.Key == nil {
		return diagnostic.Pos{File: w.path}
	}
	return PosOf(o.Key)
}
