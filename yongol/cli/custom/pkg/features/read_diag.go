//ff:func feature=features type=util control=sequence
//ff:what readDiag — 파일·폴더를 읽지 못한 FTP-001 진단 하나(위치는 경로만)
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// readDiag builds the FTP-001 diagnostic for a path that cannot be read.
func readDiag(path, msg, advice string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: msg, Advice: advice}
}
