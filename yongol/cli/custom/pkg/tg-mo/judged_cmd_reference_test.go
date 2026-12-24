//ff:func feature=tgmo type=util control=selection
//ff:what judgedCmd — 생성 model do가 입력을 Params·단일 값으로 넘기는 쿼리 종류인가(:copyfrom·batch 아님)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// judgedCmd reports whether the generated model do passes its inputs to
// q as a Params struct or a single value: :copyfrom and the batch kinds
// take lists and are not judged.
func judgedCmd(q *schema.Query) bool {
	switch q.Cmd {
	case schema.CmdCopyFrom, schema.CmdBatchExec, schema.CmdBatchMany, schema.CmdBatchOne:
		return false
	default:
		return true
	}
}
