//ff:func feature=oatg type=test control=sequence
//ff:what OATGV-004 — 선언하지 않은 거절 code와 JSON 본문 스키마 없는 응답(default)의 code를 code 위치에 내고, JSON 본문 있는 범위(4XX)로 선언된 code는 내지 않는다
package oatg

import (
	"strings"
	"testing"
)

func TestOatgv004RejectNotDeclared(t *testing.T) {
	got := oatgv004RejectNotDeclared(testInput(t, "CreatePost",
		"{code: 409, message: \"x\"} 로 `error`.`Response` 한다",
		"{code: 500, message: \"x\"} 로 `error`.`Response` 한다"))
	if len(got) != 1 || got[0].Pos.Line != 12 || got[0].Pos.Col != 13 || !strings.Contains(got[0].Message, "error code 500 is not declared by CreatePost (POST /posts) (declared: 201, 202, 4XX)") {
		t.Fatalf("%+v", got)
	}
	got = oatgv004RejectNotDeclared(testInput(t, "ReplacePost", "{code: 503, message: \"x\"} 로 `error`.`Response` 한다"))
	if len(got) != 1 || got[0].Pos.Line != 11 || got[0].Pos.Col != 13 || !strings.Contains(got[0].Message, "error code 503 is declared by ReplacePost (PUT /posts/{id}) without an application/json body schema") {
		t.Fatalf("default without JSON: %+v", got)
	}
}
