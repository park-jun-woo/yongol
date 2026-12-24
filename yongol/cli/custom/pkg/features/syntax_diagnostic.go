//ff:func feature=features type=parser control=sequence
//ff:what syntaxDiagnostic — yaml.v3 문법 오류를 줄 번호가 있는 FTP-002 진단으로
package features

import (
	"regexp"
	"strconv"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

var reLine = regexp.MustCompile(`line (\d+)`)

// syntaxDiagnostic turns a yaml.v3 syntax error into FTP-002. yaml.v3 gives
// a line but no column; Col stays 0.
func syntaxDiagnostic(path string, err error) diagnostic.Diagnostic {
	line := 0
	if m := reLine.FindStringSubmatch(err.Error()); m != nil {
		line, _ = strconv.Atoi(m[1])
	}
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path, Line: line}, Code: CodeSyntax, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Message: err.Error()}
}
