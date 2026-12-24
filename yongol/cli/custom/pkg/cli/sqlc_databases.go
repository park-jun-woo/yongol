//ff:func feature=cli type=util control=iteration dimension=1
//ff:what sqlcDatabases — sqlc.yaml이 있는 DB 폴더 이름들
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func sqlcDatabases(fs *yongol.Fullstack) []string {
	var out []string
	for name := range fs.Databases {
		if isFile(filepath.Join(fs.SpecsDir, "dbs", name), "sqlc.yaml") {
			out = append(out, name)
		}
	}
	return out
}
