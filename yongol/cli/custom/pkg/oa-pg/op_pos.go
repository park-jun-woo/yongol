//ff:func feature=oapg type=util control=selection
//ff:what opPos — operation의 operationId 키 위치(없으면 operation 키, 그것도 없으면 문서 파일)
package oapg

import (
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// opPos is the position of the operationId field of operation o, or of
// its method key when that is not recorded, or of the document file.
func opPos(o operation) diagnostic.Pos {
	if o.Op.Origin == nil {
		return diagnostic.Pos{File: o.Doc.File}
	}
	if l, ok := o.Op.Origin.Fields.Lookup("operationId"); ok {
		return openapi.PosOf(&l)
	}
	if o.Op.Origin.Key == nil {
		return diagnostic.Pos{File: o.Doc.File}
	}
	return openapi.PosOf(o.Op.Origin.Key)
}
