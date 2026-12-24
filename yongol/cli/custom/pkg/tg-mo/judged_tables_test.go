//ff:func feature=tgmo type=test control=sequence
//ff:what judgedTables — 자기 사안과 do 조건에서 닿는 자원 전이 사안의 테이블; 닿지 않으면 비어 있음
package tgmo

import "testing"

func TestJudgedTables(t *testing.T) {
	cs, d := scopeFixture(t, "`response`.`NoContent` 한다")
	if got := judgedTables(cs, d, map[string]bool{transitionKey("posts", "행 있음"): true}); len(got) != 1 || !got["posts"] {
		t.Fatalf("own case: %v", got)
	}
	keys := map[string]bool{transitionKey("posts", "위임"): true}
	if got := judgedTables(cs, d, keys); len(got) != 0 {
		t.Fatalf("not reached: %v", got)
	}
	cs, d = scopeFixture(t, "`자원`.`위임` 이 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다")
	if got := judgedTables(cs, d, keys); len(got) != 1 || !got["posts"] {
		t.Fatalf("do condition: %v", got)
	}
}
