//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditDatabases — ParseAll이 읽은 데이터베이스를 이름순 감사 항목으로 옮긴다. 선언한 DB가 없으면 미확정이라 nil
package cli

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// auditDatabases gives nil (JSON null) when the specs declare no database:
// user Go code may still use one, so "none" is not established.
func auditDatabases(fs *yongol.Fullstack) ([]auditDatabase, error) {
	var out []auditDatabase
	for _, name := range slices.Sorted(maps.Keys(fs.Databases)) {
		db := fs.Databases[name]
		if db == nil {
			continue
		}
		if err := auditName("database", name); err != nil {
			return nil, err
		}
		tables, err := auditTables(db.Tables)
		if err != nil {
			return nil, err
		}
		out = append(out, auditDatabase{Name: name, Tables: tables})
	}
	return out, nil
}
