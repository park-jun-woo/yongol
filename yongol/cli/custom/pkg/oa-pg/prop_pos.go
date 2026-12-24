//ff:func feature=oapg type=util control=selection
//ff:what propPos — 속성 키의 위치(기록이 없으면 문서 파일)
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// propPos is the position of property s's key, or of the document file
// when its origin is not recorded. The column is kin-openapi's character
// count (openapi.PosOf).
func propPos(doc *openapi.Document, s *openapi3.Schema) diagnostic.Pos {
	if s.Origin == nil || s.Origin.Key == nil {
		return diagnostic.Pos{File: doc.File}
	}
	return openapi.PosOf(s.Origin.Key)
}
