//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what queryCmd — sqlc가 아는 열 가지 결과 종류만 콜론 뗀 QueryCmd로 바꾸고 그 밖은 false인지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestQueryCmd(t *testing.T) {
	cases := []struct {
		word   string
		want   schema.QueryCmd
		wantOK bool
	}{
		{":one", schema.CmdOne, true},
		{":many", schema.CmdMany, true},
		{":exec", schema.CmdExec, true},
		{":execrows", schema.CmdExecRows, true},
		{":execresult", schema.CmdExecResult, true},
		{":execlastid", schema.CmdExecLastID, true},
		{":copyfrom", schema.CmdCopyFrom, true},
		{":batchexec", schema.CmdBatchExec, true},
		{":batchmany", schema.CmdBatchMany, true},
		{":batchone", schema.CmdBatchOne, true},
		{"one", "", false},
		{":One", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, ok := queryCmd(tc.word)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("queryCmd(%q) = (%q, %v), want (%q, %v)", tc.word, got, ok, tc.want, tc.wantOK)
		}
	}
}
