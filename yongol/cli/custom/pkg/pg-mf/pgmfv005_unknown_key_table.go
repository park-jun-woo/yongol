//ff:func feature=pgmf type=rule control=sequence
//ff:what PGMFV-005 — backend.auth.api_key.table이 user_table과 같은 DB의 DDL 테이블이 아니거나, 그 DB에 sqlc.yaml이 없다(위치: table 키)
package pgmf

import (
	"fmt"
	"strings"
)

// pgmfv005UnknownKeyTable finds an api_key.table the generated server
// cannot look keys up in: no database creates it, none creates it beside
// the user_table (the two are joined), or the database has no sqlc.yaml,
// without which no database code is generated. A missing user_table is
// PGMFV-001.
func pgmfv005UnknownKeyTable(in *input) []finding {
	k := in.Auth.APIKey
	if k == nil || k.Table == "" {
		return nil
	}
	pos := in.Source.At("backend.auth.api_key.table")
	if len(in.KeyDBs) == 0 {
		return []finding{{Pos: pos, Message: fmt.Sprintf("backend.auth.api_key.table %q is no table of the database of user_table %q", k.Table, in.Auth.UserTable), Advice: "Name the table as its DDL writes it, or add its CREATE TABLE beside the user_table under specs/dbs/<DB>/"}}
	}
	if len(in.NoSQLC) > 0 {
		return []finding{{Pos: pos, Message: fmt.Sprintf("backend.auth.api_key.table %q is in database %s, which has no sqlc.yaml: no database code is generated to look keys up with", k.Table, strings.Join(in.NoSQLC, ", ")), Advice: "Add specs/dbs/<DB>/sqlc.yaml and the queries that issue and revoke keys"}}
	}
	return nil
}
