//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-006 — 응답 값 꼴이 스키마 형과 다르면 값 위치에 내고, 맞는 값·request 입력·모르는 값·없는 키·열린 스키마는 건너뛴다
package oatg

import (
	"strings"
	"testing"
)

func TestOatgv006ResponseValueType(t *testing.T) {
	got := oatgv006ResponseValueType(testInput(t, "CreatePost",
		"{id: \"1\", title: 맥락[\"request\"][\"title\"], zz: 1} 로 `response`.`JSON` 한다",
		"{id: 맥락[\"request\"][\"body-text\"], title: 맥락[\"current-claim\"][\"x\"]} 로 `response`.`JSON` 한다",
		"{status: 409, body: {code: 3}} 로 `response`.`JSONStatus` 한다",
		"{id: 1, title: null} 로 `response`.`JSON` 한다"))
	if len(got) != 3 || got[0].Pos.Line != 11 || got[0].Pos.Col != 11 {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got[0].Message, `response value id is string literal "1", but the 201 response schema of CreatePost (POST /posts) has integer`) {
		t.Errorf("literal: %s", got[0].Message)
	}
	if !strings.Contains(got[1].Message, "id is string") || !strings.Contains(got[2].Message, "code is integer") || !strings.Contains(got[2].Message, "409") {
		t.Errorf("%s / %s", got[1].Message, got[2].Message)
	}
	if got := oatgv006ResponseValueType(testInput(t, "ListPosts", "{x: 1} 로 `response`.`JSON` 한다")); got != nil {
		t.Fatalf("open: %+v", got)
	}
}
