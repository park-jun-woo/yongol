//ff:func feature=tgmo type=test control=sequence
//ff:what writesResult — :exec·batch만 아니다
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestWritesResult(t *testing.T) {
	for _, c := range []schema.QueryCmd{schema.CmdOne, schema.CmdMany, schema.CmdExecRows, schema.CmdCopyFrom} {
		if !writesResult(c) {
			t.Errorf("%s", c)
		}
	}
	for _, c := range []schema.QueryCmd{schema.CmdExec, schema.CmdBatchExec, schema.CmdBatchMany, schema.CmdBatchOne} {
		if writesResult(c) {
			t.Errorf("%s", c)
		}
	}
}
