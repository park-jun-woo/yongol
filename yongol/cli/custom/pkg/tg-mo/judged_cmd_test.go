//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what judgedCmd — :copyfrom·batch만 아님
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestJudgedCmd(t *testing.T) {
	for _, cmd := range []schema.QueryCmd{schema.CmdOne, schema.CmdMany, schema.CmdExec, schema.CmdExecRows, schema.CmdExecResult, schema.CmdExecLastID, schema.CmdCopyFrom, schema.CmdBatchExec, schema.CmdBatchMany, schema.CmdBatchOne} {
		ctx := tangine.NewContext()
		ctx.Set("command", string(cmd))
		ctx.Set("parameters", 1)
		ctx.Set("arguments", 0)
		score, _ := policy.CheckingTGMOV004(ctx, nil)
		if (score > 0) != judgedCmd(&schema.Query{Cmd: cmd}) {
			t.Errorf("TGMOV-004 command %s = %v", cmd, score)
		}
	}
	for _, c := range []schema.QueryCmd{schema.CmdOne, schema.CmdMany, schema.CmdExec, schema.CmdExecRows, schema.CmdExecResult, schema.CmdExecLastID} {
		if !judgedCmd(&schema.Query{Cmd: c}) {
			t.Errorf("%s", c)
		}
	}
	for _, c := range []schema.QueryCmd{schema.CmdCopyFrom, schema.CmdBatchExec, schema.CmdBatchMany, schema.CmdBatchOne} {
		if judgedCmd(&schema.Query{Cmd: c}) {
			t.Errorf("%s", c)
		}
	}
}
