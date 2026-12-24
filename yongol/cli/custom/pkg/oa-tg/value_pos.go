//ff:func feature=oatg type=util control=sequence
//ff:what valuePos — 응답 값이 TANGDOWN 문서에서 시작하는 위치(값 구간이 없으면 응답 함수 위치)
package oatg

import (
	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// valuePos is where the value arg of the response do a starts in its
// document; a's response function when the value span is not recorded.
func valuePos(a answer, arg ast.DoArg) diagnostic.Pos {
	if arg.ValueSpan.Line == 0 {
		return a.Pos
	}
	return diagnostic.Pos{File: a.Pos.File, Line: arg.ValueSpan.Line, Col: arg.ValueSpan.Col}
}
