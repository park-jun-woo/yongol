//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-005 — 빠진 required 속성을 응답 함수 위치에 내고, 키를 모르는 본문·스키마 없는 응답은 건너뛴다
package oatg

import (
	"strings"
	"testing"
)

func TestOatgv005RequiredKeyMissing(t *testing.T) {
	got := oatgv005RequiredKeyMissing(testInput(t, "CreatePost",
		"{title: \"a\"} 로 `response`.`JSON` 한다",
		"{status: 201, body: 맥락[\"request\"]} 로 `response`.`JSONStatus` 한다",
		"{status: 500, body: {}} 로 `response`.`JSONStatus` 한다",
		"{id: 1, title: \"a\"} 로 `response`.`JSON` 한다"))
	if len(got) != 1 || got[0].Pos.Line != 11 || !strings.Contains(got[0].Message, `response.JSON leaves out "id", required by the 201 response schema of CreatePost (POST /posts)`) {
		t.Fatalf("%+v", got)
	}
}
