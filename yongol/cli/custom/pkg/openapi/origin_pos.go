//ff:func feature=openapi type=util control=sequence
//ff:what originPos — 요소 Origin의 키 위치(기록이 없으면 파일)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// originPos returns the position of the key that opens the element whose
// origin is o, or the file path alone when kin-openapi recorded none.
func originPos(path string, o *openapi3.Origin) diagnostic.Pos {
	if o == nil || o.Key == nil {
		return diagnostic.Pos{File: path}
	}
	return PosOf(o.Key)
}
