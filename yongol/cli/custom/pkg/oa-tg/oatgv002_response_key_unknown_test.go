//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-002 — 응답 스키마에 없는 본문 키를 그 키 위치에 내고, 열린 스키마·스키마 없는 응답(OATGV-003 몫)은 건너뛴다
package oatg

import (
	"strings"
	"testing"
)

func TestOatgv002ResponseKeyUnknown(t *testing.T) {
	got := oatgv002ResponseKeyUnknown(testInput(t, "CreatePost",
		"{id: 1, tilte: \"a\"} 로 `response`.`JSON` 한다",
		"{status: 409, body: {code: \"x\", why: \"y\"}} 로 `response`.`JSONStatus` 한다",
		"{status: 202, body: {zz: 1}} 로 `response`.`JSONStatus` 한다",
		"{status: 500, body: {zz: 1}} 로 `response`.`JSONStatus` 한다"))
	if len(got) != 2 || got[0].Pos.Line != 11 || got[0].Pos.Col != 14 || !strings.Contains(got[0].Message, `"tilte"`) || !strings.Contains(got[1].Message, `"why" is not a property of the 409 response schema`) {
		t.Fatalf("%+v", got)
	}
	if got := oatgv002ResponseKeyUnknown(testInput(t, "ListPosts", "{anything: 1} 로 `response`.`JSON` 한다")); got != nil {
		t.Fatalf("open: %+v", got)
	}
}
