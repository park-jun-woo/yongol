//ff:func feature=tgmo type=test control=sequence
//ff:what isReject — 조건 사안에 걸린 tangstd/errors Response do만
package tgmo

import "testing"

func TestIsReject(t *testing.T) {
	_, d := scopeFixture(t,
		"`무관` 이 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다",
		"{code: 404, message: \"x\"} 로 `error`.`Response` 한다",
		"`무관` 이면 `response`.`NoContent` 한다")
	execs := d.AST.Provides[0].Execs
	if !isReject(d.AST, execs[0]) || isReject(d.AST, execs[1]) || isReject(d.AST, execs[2]) {
		t.Fatalf("execs: %+v", execs)
	}
}
