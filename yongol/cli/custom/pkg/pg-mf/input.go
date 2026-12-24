//ff:type feature=pgmf type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(manifest 인증·역할과 원문 위치, user_table 정의, API 키 테이블, 이름별 DDL 테이블)
package pgmf

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// input is what the rules read: backend.auth and the root roles of the
// manifest with where each was written, the DDL tables of every database
// by table name (one name may be created by several databases), and the
// definitions of the table backend.auth.user_table names (UserTables,
// empty when no database creates it). With backend.auth.api_key, KeyDBs
// are the databases that create its table beside the user_table, KeyTables
// the definitions there and NoSQLC those of KeyDBs without sqlc.yaml.
type input struct {
	Auth       *manifest.Auth
	Roles      []manifest.Role
	Source     *manifest.Source
	Tables     map[string][]schema.Table
	UserTables []schema.Table
	KeyTables  []schema.Table
	KeyDBs     []string
	NoSQLC     []string
}
