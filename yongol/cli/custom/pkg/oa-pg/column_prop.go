//ff:type feature=oapg type=model
//ff:what columnProp — 테이블을 가리키는 스키마의 속성 하나와 그 속성이 가리키는 열 하나의 짝
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// columnProp pairs an inline property of a components.schemas schema
// naming a DDL table with the column of the same name of one table of
// that name.
type columnProp struct {
	Doc    *openapi.Document
	Schema string // the components.schemas name
	Prop   string
	S      *openapi3.Schema // the property
	Table  schema.Table
	Column schema.Column
}
