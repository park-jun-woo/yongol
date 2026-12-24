//ff:func feature=cli type=util control=sequence
//ff:what usageDiag — yongl 호출 자체의 잘못(YGC 코드)을 진단 하나로. 파일 자리에는 프로그램 이름 yongl
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// usageDiag is the diagnostic of a wrong yongl call: code is one of the YGC
// codes (codes.yaml) and msg says what was wrong. It concerns no specs
// file, so the program name stands in the file position, as command-line
// tools prefix their errors: "yongl:0:0: YGC-002 [check]: ...".
func usageDiag(code, msg string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "yongl"}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: code, Message: msg}
}
