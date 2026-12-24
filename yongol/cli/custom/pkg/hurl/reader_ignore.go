//ff:func feature=hurl type=parser control=sequence
//ff:what reader.ignore — Hurl이 읽고도 버리는 입력을 HUP-003 진단으로 남긴다
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// ignore records text that Hurl 6.0.0 accepts but does not use, so it is
// never dropped silently. message says what is ignored.
func (r *reader) ignore(at diagnostic.Pos, message string) {
	*r.ignored = append(*r.ignored, diagnostic.Diagnostic{Pos: at, Phase: diagnostic.PhaseParse, Code: CodeIgnoredInput, Level: diagnostic.LevelCheck, Message: message})
}
