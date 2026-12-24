//ff:func feature=mopg type=util control=sequence
//ff:what isCatalogRef — PostgreSQL 카탈로그 테이블 참조인지(pg_catalog·information_schema, 한정 없는 pg_*)
package mopg

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// isCatalogRef reports whether r names a PostgreSQL system catalog table,
// which sqlc knows without any DDL.
func isCatalogRef(r schema.TableRef) bool {
	if r.Schema == "pg_catalog" || r.Schema == "information_schema" {
		return true
	}
	return r.Schema == "" && strings.HasPrefix(r.Name, "pg_")
}
