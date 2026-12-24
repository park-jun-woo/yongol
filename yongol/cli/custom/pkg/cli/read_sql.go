//ff:func feature=cli type=parser control=sequence
//ff:what readSQL — .sql 파일을 읽어 parse에 넘긴다. 못 읽으면 code(PGP-001·MOP-001) 진단 하나(OS 오류 원문)
package cli

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readSQL reads the file at path and returns what parse reports on it; a
// read error is one check-level parse diagnostic with code and the OS
// error text, as the package's dir readers do.
func readSQL(path, code string, parse func(string, []byte) []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	src, err := os.ReadFile(path)
	if err != nil {
		return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: code, Message: err.Error()}}
	}
	return parse(path, src)
}
