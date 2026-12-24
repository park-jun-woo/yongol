//ff:func feature=cli type=util control=sequence
//ff:what layoutDiag — TANGDOWN PATH가 services 배치에 맞지 않음을 알리는 YGP-002(check, parse) 진단 하나
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// layoutDiag is the YGP-002 diagnostic at path with msg: the path given to
// `yongl tangdown check` fits no services layout.
func layoutDiag(path, msg string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeLayout, Message: msg}
}
