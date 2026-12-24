//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-001 — 본문 속성·매개변수에 없는 request 이름, 경로 매개변수를 읽는 query를 그 경로 위치에 낸다
package oatg

import (
	"strings"
	"testing"
)

func TestOatgv001RequestNameUnknown(t *testing.T) {
	got := oatgv001RequestNameUnknown(testInput(t, "CreatePost",
		"{a: 맥락[\"request\"][\"titel\"], b: 맥락[\"request\"][\"body-text\"], c: 맥락[\"query\"][\"title\"]} 로 `모델`.`PostCreate` 한다"))
	if len(got) != 2 || got[0].Pos.Line != 11 || got[0].Pos.Col != 10 || !strings.Contains(got[0].Message, `request "titel" is not a parameter or request body property of CreatePost (POST /posts)`) {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got[1].Message, `query "title" is not a query, header or cookie parameter`) {
		t.Errorf("query: %+v", got[1])
	}
	got = oatgv001RequestNameUnknown(testInput(t, "ReplacePost",
		"{a: 맥락[\"request\"][\"body\"], b: 맥락[\"request\"][\"id\"], c: 맥락[\"query\"][\"x-request-id\"], d: 맥락[\"query\"][\"id\"]} 로 `모델`.`PostReplace` 한다"))
	if len(got) != 1 || !strings.Contains(got[0].Message, `query "id"`) || !strings.Contains(got[0].Advice, "[X-Request-Id]") {
		t.Fatalf("replace: %+v", got)
	}
}
