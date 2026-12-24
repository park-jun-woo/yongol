//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what readSQLDir — 디렉터리 바로 아래 *.sql 파일을 이름 순으로 읽는다(읽기 실패는 주어진 코드로 진단)
package postgres

import (
	"os"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readSQLDir reads the .sql files directly inside dir in name order
// (os.ReadDir sorts). Unreadable directories and files are reported with
// code (schema.CodeRead for DDL, schema.CodeQueryRead for queries).
func readSQLDir(dir, code string) ([]source, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: dir}, code, err.Error())}
	}
	var srcs []source
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		if !isSQLFile(e) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			diags = append(diags, newDiagnostic(diagnostic.Pos{File: path}, code, err.Error()))
			continue
		}
		srcs = append(srcs, source{path: path, src: b})
	}
	return srcs, diags
}
