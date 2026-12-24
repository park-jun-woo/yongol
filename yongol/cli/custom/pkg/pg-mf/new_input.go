//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what newInput — manifest 인증·역할과 DB 이름 순 DDL 테이블을 규칙 입력에 펼치고 user_table 정의를 찾아 둔다
package pgmf

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// newInput keeps backend.auth, the root roles and the source positions of
// doc, indexes the tables of every database by table name in database name
// order, and picks the definitions of the user_table (userTables)
// and of the API key table (bindKeyTables).
func newInput(doc *manifest.Document, tables map[string][]schema.Table, sqlc []string) *input {
	in := &input{Auth: doc.Manifest.Backend.Auth, Roles: doc.Manifest.Roles, Source: doc.Source, Tables: map[string][]schema.Table{}}
	if in.Source == nil {
		in.Source = &manifest.Source{}
	}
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
	in.UserTables = userTables(in.Tables, in.Auth.UserTable)
	in.bindKeyTables(dbs, tables, sqlc)
	return in
}
