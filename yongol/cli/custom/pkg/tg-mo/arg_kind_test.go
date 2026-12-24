//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what argKind — 리터럴은 그 꼴(. e E 없는 숫자는 정수), 맥락 참조는 ctxKind, 모르는 종류는 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgKind(t *testing.T) {
	in := &input{}
	c := testCall(schema.CmdOne, nil)
	for _, tc := range []struct {
		arg  ast.DoArg
		want valueKind
	}{
		{ast.DoArg{Kind: ast.StringArg, Value: "7"}, valueString},
		{ast.DoArg{Kind: ast.NumberArg, Value: "-12"}, valueInteger},
		{ast.DoArg{Kind: ast.NumberArg, Value: "2.5"}, valueNumber},
		{ast.DoArg{Kind: ast.NumberArg, Value: "1e3"}, valueNumber},
		{ast.DoArg{Kind: ast.NumberArg, Value: "1E3"}, valueNumber},
		{ast.DoArg{Kind: ast.BoolArg, Value: "true"}, valueBool},
		{ast.DoArg{Kind: ast.NullArg}, valueNull},
		{ast.DoArg{Kind: ast.ObjectArg}, valueObject},
		{ast.DoArg{Kind: ast.ArrayArg}, valueArray},
		{ast.DoArg{Kind: "other", Value: "x"}, valueUnknown},
		{ast.DoArg{Kind: ast.CtxArg, Value: "client", Sub: "ip"}, valueString},
		{ast.DoArg{Kind: ast.CtxArg, Value: "request"}, valueRoot},
		{ast.DoArg{Kind: ast.CtxArg, Value: "posts"}, valueUnknown},
	} {
		if got := argKind(tc.arg, c, nil, in); got != tc.want {
			t.Errorf("%+v: got %q, want %q", tc.arg, got, tc.want)
		}
	}
}
