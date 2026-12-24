//ff:func feature=cli type=util control=iteration dimension=1
//ff:what databaseTables — ParseAll이 읽은 DB별 DDL 테이블(DB 폴더 이름 → 테이블). 테이블이 있는 DB가 없으면 nil
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// databaseTables maps the folder name of every database that has a DDL
// table to its tables, as the cross checks want them. A project with no
// table gives nil.
func databaseTables(fs *yongol.Fullstack) map[string][]schema.Table {
	var out map[string][]schema.Table
	for name, db := range fs.Databases {
		if db == nil || len(db.Tables) == 0 {
			continue
		}
		if out == nil {
			out = map[string][]schema.Table{}
		}
		out[name] = db.Tables
	}
	return out
}
