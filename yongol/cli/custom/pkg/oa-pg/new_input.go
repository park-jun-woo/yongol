//ff:func feature=oapg type=util control=iteration dimension=2
//ff:what newInput — app별 OpenAPI 문서와 DB 이름 순 DDL 테이블을 규칙 입력에 펼친다
package oapg

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// newInput keeps the OpenAPI documents of apis and indexes the tables of
// every database by table name in database name order.
func newInput(apis map[string]*openapi.Document, tables map[string][]schema.Table) *input {
	in := &input{APIs: apis, Tables: map[string][]schema.Table{}}
	dbs := make([]string, 0, len(tables))
	for db := range tables {
		dbs = append(dbs, db)
	}
	slices.Sort(dbs)
	for _, db := range dbs {
		for _, t := range tables[db] {
			in.Tables[t.Name] = append(in.Tables[t.Name], t)
		}
	}
	return in
}
