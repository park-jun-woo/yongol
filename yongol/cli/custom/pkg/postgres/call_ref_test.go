//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what callRef — sqlc.<함수>(인자) 꼴만 표기로 읽고, 모르는 함수·인자 수·인자 꼴이 틀리면 err를 채우는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCallRef(t *testing.T) {
	cases := []struct {
		name     string
		sql      string
		want     sqlcRef
		wantNext int
		wantOK   bool
	}{
		{"too few tokens", "sqlc.arg", sqlcRef{}, 1, false},
		{"no dot", "sqlc + a (b)", sqlcRef{}, 1, false},
		{"no function word", "sqlc.(a)(b)", sqlcRef{}, 1, false},
		{"no parenthesis", "sqlc.arg + x", sqlcRef{}, 1, false},
		{"unclosed parenthesis", "sqlc.arg(x", sqlcRef{}, 1, false},
		{"unknown function", "sqlc.foo(x)", sqlcRef{start: 0, end: 11,
			err: "unknown function sqlc.foo: sqlc knows sqlc.arg, sqlc.narg, sqlc.slice and sqlc.embed"}, 6, true},
		{"no argument", "sqlc.arg()", sqlcRef{style: schema.ParamArg, start: 0, end: 10,
			err: "expected 1 parameter to sqlc.arg; got 0"}, 5, true},
		{"two arguments", "sqlc.narg(a, b)", sqlcRef{style: schema.ParamNarg, start: 0, end: 15,
			err: "expected 1 parameter to sqlc.narg; got 2"}, 8, true},
		{"number argument", "sqlc.slice(1)", sqlcRef{style: schema.ParamSlice, start: 0, end: 13,
			err: `expected parameter to sqlc.slice to be a name, a 'string' or a "quoted identifier"; got "1"`}, 6, true},
		{"broken string", "sqlc.arg('a'\n'b')", sqlcRef{style: schema.ParamArg, start: 0, end: 17, quoted: true,
			err: `expected parameter to sqlc.arg to be a name, a 'string' or a "quoted identifier"; got "'a'\n'b'"`}, 6, true},
		{"dotted name, function case folded", "sqlc.Arg(u.id) + 1", sqlcRef{style: schema.ParamArg, start: 0, end: 14,
			name: "u.id", ident: "u.id"}, 8, true},
		{"embed string", "sqlc.embed('t')", sqlcRef{embed: true, start: 0, end: 15, name: "t", ident: "t", quoted: true}, 6, true},
		{"quoted identifier", `sqlc.arg("X")`, sqlcRef{style: schema.ParamArg, start: 0, end: 13,
			name: "X", ident: `"X"`, quoted: true}, 6, true},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		ref, next, ok := callRef(f, 0)
		if ref != tc.want || next != tc.wantNext || ok != tc.wantOK {
			t.Errorf("%s: callRef = (%+v, %d, %v), want (%+v, %d, %v)", tc.name, ref, next, ok, tc.want, tc.wantNext, tc.wantOK)
		}
	}
}
