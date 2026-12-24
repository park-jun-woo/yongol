//ff:type feature=oapg type=model
//ff:what tableSchema — 테이블을 가리키는 components.schemas 스키마 하나(app 문서, 이름, 스키마, 같은 이름 테이블들)
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// tableSchema is one inline components.schemas schema of one app whose
// name names a DDL table (tableName), with the tables of that name in
// every database.
type tableSchema struct {
	Doc    *openapi.Document
	Name   string
	Schema *openapi3.Schema
	Tables []schema.Table
}
