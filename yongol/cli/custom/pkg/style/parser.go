//ff:type feature=style type=model
//ff:what parser — 토큰 열을 부분집합 문법으로 읽는 상태(시트, 토큰, 현재 자리, 진단)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// parser walks the token list of one sheet. It never stops at the first
// problem: a statement outside the subset is reported and skipped.
type parser struct {
	sheet *Sheet
	toks  []tok
	i     int
	diags []diagnostic.Diagnostic
	comp  *Component // component whose body is being read
}
