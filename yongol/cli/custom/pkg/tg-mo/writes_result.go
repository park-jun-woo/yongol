//ff:func feature=tgmo type=util control=selection
//ff:what writesResult — 생성 model do가 출력 result를 쓰는 쿼리 종류인가(:exec·batch 아님)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// writesResult reports whether the generated model do writes a result for
// a query of kind cmd: :exec returns only an error and the batch kinds
// return batch results it does not write.
func writesResult(cmd schema.QueryCmd) bool {
	switch cmd {
	case schema.CmdExec, schema.CmdBatchExec, schema.CmdBatchMany, schema.CmdBatchOne:
		return false
	default:
		return true
	}
}
