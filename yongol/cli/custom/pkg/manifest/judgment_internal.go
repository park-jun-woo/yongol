//ff:func feature=manifest type=rule control=sequence
//ff:what judgment.internal — 판정 그래프의 내부 오류 하나를 MFV-056 진단으로 더한다(tangine 원문을 메시지에)
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// internal adds one MFV-056 diagnostic at the manifest file. cause is
// tangine's error text or panic value, kept as is.
func (j *judgment) internal(cause string) {
	j.diags = append(j.diags, diagnostic.Diagnostic{
		Pos: diagnostic.Pos{File: j.src.File}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeInternal,
		Message: "internal error: the rule graph could not be built or evaluated: " + cause,
	})
}
