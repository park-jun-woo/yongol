//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what Document.puts — 업무가 채널을 쓰는지: 그 주소로 Frames를 부르거나, 받는 메시지가 없는 채널이면 send를 부른다
package asyncapi

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// puts reports whether one of the yongol/async statements execs uses the
// channel ch. Received messages reach the operations only through Frames.
// An address that is not written in place is known at run time only and
// counts.
func (d *Document) puts(ch *Channel, execs []tangdown.OpExec) bool {
	onChannel := func(o *Operation) bool { return o.Channel == ch }
	sendsOnly := !slices.ContainsFunc(d.Receives(), onChannel)
	other := func(a ast.DoArg) bool { return a.Name == "address" && a.Kind == ast.StringArg && a.Value != ch.Address }
	for _, e := range execs {
		name := e.Exec.Func.Name
		framed := name == "Frames" && !slices.ContainsFunc(e.Exec.Args, other)
		if framed || sendsOnly && slices.ContainsFunc(d.Sends(), func(o *Operation) bool { return onChannel(o) && o.Key == name }) {
			return true
		}
	}
	return false
}
