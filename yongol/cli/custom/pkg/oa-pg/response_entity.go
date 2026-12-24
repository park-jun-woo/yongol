//ff:func feature=oapg type=util control=selection
//ff:what responseEntity — 응답 스키마가 돌려주는 엔티티(테이블을 가리키는 components 스키마 이름; $ref면 그 이름, 인라인이면 열 모음으로, 아니면 빈 글자)
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// responseEntity is the entity a response schema ref of doc returns: the
// components.schemas name that names a DDL table (tableName). A $ref
// gives its own name when that names a table; an inline object gives
// the one schema its properties are all columns of (inlineEntity). ""
// when the response returns no entity (lists, wrappers, other shapes).
func responseEntity(in *input, doc *openapi.Document, ref *openapi3.SchemaRef) string {
	if ref.Ref == "" {
		return inlineEntity(in, doc, sortedKeys(ref.Value.Properties))
	}
	if name := refName(ref.Ref); len(in.Tables[tableName(name)]) > 0 {
		return name
	}
	return ""
}
