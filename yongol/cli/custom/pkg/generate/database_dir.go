//ff:func feature=generate type=util control=iteration dimension=1
//ff:what databaseDir — 생성할 DB의 폴더 specs/dbs/<이름>(DB가 없으면 "", 둘 이상이면 오류: 생성은 아직 DB 하나)
package generate

import (
	"fmt"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// dbsDir holds one folder per database under the specs directory.
const dbsDir = "dbs"

// databaseDir returns the folder of the one database to generate,
// <specs>/dbs/<name>, or "" when fs has no database. Several databases
// are an error: the generator supports one database for now (Check
// reports it first as a diagnostic).
func databaseDir(fs *yongol.Fullstack) (string, error) {
	if multipleDatabases(fs) {
		return "", fmt.Errorf("%d databases under %s: yongl gen generates one database for now (%s)", len(fs.Databases), filepath.Join(fs.SpecsDir, dbsDir), schema.CodeSeveralDatabases)
	}
	for name := range fs.Databases {
		return filepath.Join(fs.SpecsDir, dbsDir, name), nil
	}
	return "", nil
}
