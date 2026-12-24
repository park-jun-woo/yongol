//ff:func feature=opencli type=helper control=sequence
//ff:what issue — OpenCLI 진단을 공통 진단으로 변환
package opencli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func issue(path, code, msg string) diagnostic.Diagnostic {
	phase := diagnostic.PhaseValidate
	if code == CodeRead || code == CodeSpec {
		phase = diagnostic.PhaseParse
	}
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: phase, Level: diagnostic.LevelCheck, Code: code, Message: msg}
}
