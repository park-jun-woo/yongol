//ff:func feature=postgres type=util control=sequence
//ff:what isSQLFile — 디렉터리 항목이 읽을 DDL 파일(숨김 아닌 *.sql 파일)인지
package postgres

import (
	"io/fs"
	"strings"
)

// isSQLFile reports whether a directory entry is a DDL input: a regular
// (non-directory) file named *.sql that is not hidden. Hidden files such
// as .latest_schema.sql are tool output, not input.
func isSQLFile(e fs.DirEntry) bool {
	name := e.Name()
	return !e.IsDir() && strings.HasSuffix(name, ".sql") && !strings.HasPrefix(name, ".")
}
