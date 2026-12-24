//ff:func feature=oatg type=test control=sequence
//ff:what rejectOf — errors Response의 숫자 code를 그 위치와 함께, 맥락 code·다른 함수는 거짓
package oatg

import "testing"

func TestRejectOf(t *testing.T) {
	bs := testBound(t, "CreatePost",
		"{code: 409, message: \"x\"} 로 `error`.`Response` 한다",
		"{code: 맥락[\"request\"][\"title\"], message: \"x\"} 로 `error`.`Response` 한다",
		"`response`.`NoContent` 한다")
	if r, ok := rejectOf(bs[0]); !ok || r.Code != 409 || r.Pos.Line != 11 || r.Pos.Col != 13 || r.Op.ID != "CreatePost" {
		t.Errorf("literal: %+v", r)
	}
	if _, ok := rejectOf(bs[1]); ok {
		t.Error("ctx code")
	}
	if _, ok := rejectOf(bs[2]); ok {
		t.Error("other do")
	}
}
