//ff:func feature=tgmo type=test control=sequence
//ff:what judgedAfter — do 뒤 거절의 사안이 키를 읽을 때만, do 앞에서 이미 쓴 사안·거절 아닌 do는 세지 않는다
package tgmo

import "testing"

func TestJudgedAfter(t *testing.T) {
	find := "{id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFind` 해서 {result: 맥락[\"posts\"]} 에 쓴다"
	reject := "`공유` 이 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다"
	cases := []struct {
		steps []string
		at    int
		want  bool
	}{
		{[]string{find, reject}, 0, true},
		{[]string{reject, find, reject}, 1, false},
		{[]string{find, "`무관` 이 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다"}, 0, false},
		{[]string{find, "`공유` 이면 `response`.`NoContent` 한다"}, 0, false},
		{[]string{find, "`자원`.`행 있음` 이 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다"}, 0, true},
	}
	for i, c := range cases {
		cs, d := scopeFixture(t, c.steps...)
		body := d.AST.Provides[0].Execs
		if got := judgedAfter(cs, d, call{Body: body, At: c.at}, "posts"); got != c.want {
			t.Errorf("case %d: %v", i, got)
		}
	}
}
