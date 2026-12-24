//ff:type feature=stmf type=model
//ff:what sessionWrite — action data-out의 ctx["session"]["필드"] 쓰기 하나(필드 이름, ctx 참조 위치)
package stmf

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// sessionWrite is one ctx["session"]["field"] write of an action data-out:
// the field name ("" for a bare ctx["session"]) at the position of the
// ctx reference.
type sessionWrite struct {
	Field string
	Pos   diagnostic.Pos
}
