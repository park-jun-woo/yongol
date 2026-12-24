//ff:func feature=orchestrator type=parser control=iteration dimension=1
//ff:what databaseNames — dbs/ 바로 아래 폴더 이름(= DB 이름)을 이름 순으로. 숨김·.md는 무시, 다른 파일과 읽기 실패는 PGP-001, dbs/가 없으면 DB 없음
package yongol

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// databaseNames lists the database folders directly inside dbs in name
// order (os.ReadDir sorts): each folder is one database named after it.
// Hidden entries and .md notes are ignored; any other file is reported
// (PGP-001) rather than skipped, as is a dbs that cannot be read. A dbs
// that does not exist is no database and no diagnostic.
func databaseNames(dbs string) ([]string, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dbs)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []diagnostic.Diagnostic{dbDiagnostic(dbs, err.Error())}
	}
	var names []string
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasPrefix(name, "."), !e.IsDir() && filepath.Ext(name) == ".md":
		case e.IsDir():
			names = append(names, name)
		default:
			diags = append(diags, dbDiagnostic(filepath.Join(dbs, name), "file "+name+" in dbs/ is not a database folder; a database is a folder dbs/<name>/"))
		}
	}
	return names, diags
}
