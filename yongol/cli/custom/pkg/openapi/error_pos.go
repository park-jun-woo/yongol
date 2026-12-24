//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what errorPos — 검증 오류 사슬에서 가장 안쪽 Origin을 찾아 위치로(이름 있는 필드면 그 필드)
package openapi

import (
	"errors"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// errorPos places one validation error. kin-openapi's typed validation
// errors carry the Origin of the offending element; the innermost one in
// the wrap chain is the most precise. When that error names a field the
// element has (an extra sibling, a bad "type"), the field's own position
// is used. An error with no origin (the document root) is placed at the
// file with an unknown line.
func errorPos(path string, err error) diagnostic.Pos {
	pos := diagnostic.Pos{File: path}
	for e := err; e != nil; e = errors.Unwrap(e) {
		o := errorOrigin(e)
		if o == nil {
			continue
		}
		pos = PosOf(o.Key)
		if loc, ok := o.Fields.Lookup(errorField(e)); ok {
			pos = PosOf(&loc)
		}
	}
	return pos
}
