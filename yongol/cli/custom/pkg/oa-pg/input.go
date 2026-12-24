//ff:type feature=oapg type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(app 이름별 OpenAPI 문서, 이름별 DDL 테이블)
package oapg

import (
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// input is what the rules read: the OpenAPI documents by app name and
// the DDL tables of every database by table name (one name may be created
// by several databases).
type input struct {
	APIs   map[string]*openapi.Document
	Tables map[string][]schema.Table
}
