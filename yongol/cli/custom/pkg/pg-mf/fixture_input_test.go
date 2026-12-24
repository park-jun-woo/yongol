//ff:func feature=pgmf type=test-helper control=sequence
//ff:what fixtureInput — 규칙 시험용 입력(users 테이블 하나, 클레임 ID·Role, 루트 역할 member·admin)
package pgmf

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// fixtureInput is a rule input whose user_table users has id BIGINT and
// role TEXT CHECK (role IN ('member', 'admin')), with claims ID id:int64
// and Role role:string and root roles member and admin. Every manifest
// path is at line 1 of manifest.yaml except backend.auth.user_table (2)
// and roles[1].id (3).
func fixtureInput() *input {
	users := schema.Table{Name: "users", Schema: "public",
		Columns: []schema.Column{{Name: "id", Type: schema.Type{Kind: schema.KindInteger, Bits: 64}, RawType: "int8"}, {Name: "role", Type: schema.Type{Kind: schema.KindString}, RawType: "text"}},
		Checks:  []schema.Check{{Column: "role", Values: []string{"member", "admin"}}},
	}
	src := &manifest.Source{File: "manifest.yaml", Positions: map[string]diagnostic.Pos{
		"":                        {File: "manifest.yaml", Line: 1, Col: 1},
		"backend.auth.user_table": {File: "manifest.yaml", Line: 2, Col: 5},
		"roles[1].id":             {File: "manifest.yaml", Line: 3, Col: 7},
	}}
	auth := &manifest.Auth{UserTable: "users", Claims: map[string]manifest.Claim{"ID": {Key: "id", Type: "int64"}, "Role": {Key: "role", Type: "string"}}}
	tables := map[string][]schema.Table{"users": {users}}
	return &input{Auth: auth, Roles: []manifest.Role{{ID: "member"}, {ID: "admin"}}, Source: src, Tables: tables, UserTables: tables["users"]}
}
