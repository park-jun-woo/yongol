//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-003 — 미선언 상태·JSON 없는 응답에 JSON 본문을 응답 함수 위치에 내고, 맞는 응답은 내지 않는다
package oatg

import (
	"strings"
	"testing"
)

func TestOatgv003AnswerNotDeclared(t *testing.T) {
	got := oatgv003AnswerNotDeclared(testInput(t, "CreatePost",
		"{id: 1, title: \"a\"} 로 `response`.`JSON` 한다",
		"{status: 202} 로 `response`.`JSONStatus` 한다",
		"{status: 500} 로 `response`.`JSONStatus` 한다",
		"`response`.`NoContent` 한다"))
	if len(got) != 3 || got[0].Pos.Line != 12 || got[0].Pos.Col != 24 || !strings.Contains(got[0].Message, "the 202 response of CreatePost") {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got[1].Message, "answers 500") || !strings.Contains(got[2].Message, "response.NoContent answers 204") {
		t.Errorf("%+v", got[1:])
	}
}
