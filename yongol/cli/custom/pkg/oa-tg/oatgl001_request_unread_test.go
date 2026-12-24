//ff:func feature=oatg type=test control=sequence
//ff:what OATGL-001 — 읽지 않은 요청 입력마다 업무 이름 위치에 내고, 리터럴 안 읽기·루트 통째 읽기·같은 폴더 다른 op의 do 인자는 구분한다
package oatg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestOatgl001RequestUnread(t *testing.T) {
	got := oatgl001RequestUnread(testInput(t, "CreatePost",
		"{a: {b: 맥락[\"request\"][\"body-text\"]}} 로 `모델`.`PostCreate` 한다"))
	if len(got) != 1 || got[0].Pos.Line != 10 || !strings.Contains(got[0].Message, `request input "title" of CreatePost (POST /posts) is read by no TANGDOWN document`) {
		t.Fatalf("%+v", got)
	}
	if got := oatgl001RequestUnread(testInput(t, "ReplacePost", "{a: 맥락[\"request\"]} 로 `모델`.`PostReplace` 한다")); got != nil {
		t.Fatalf("whole: %+v", got)
	}
	create := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost", "`response`.`NoContent` 한다"))
	list := parseDoc(t, "services/post/ListPosts.md", testDoc("ListPosts",
		"{a: 맥락[\"request\"][\"title\"], b: 맥락[\"request\"][\"body-text\"], c: 맥락[\"query\"][\"tag\"]} 로 `모델`.`PostList` 한다"))
	in := newInput(&tangdown.Set{Docs: []*tangdown.Document{create, list}}, map[string]*openapi.Document{"shop": parseAPI(t, testAPI)})
	if got := oatgl001RequestUnread(in); len(got) != 2 || got[0].Pos.File != "services/post/CreatePost.md" {
		t.Fatalf("other op's arguments: %+v", got)
	}
}

func TestRetiredBodyInput(t *testing.T) {
	in := testInput(t, "CreatePost", "`response`.`NoContent` 한다")
	op := *in.Endpoints[0].Op
	b := bodySchema(op.Op)
	b.Properties["title"].Value.Deprecated = true
	if !retiredBodyInput(op, "title") || retiredBodyInput(op, "body_text") {
		t.Fatal("optional deprecated property only")
	}
	b.Required = []string{"title"}
	if retiredBodyInput(op, "title") {
		t.Fatal("required field exempted")
	}
}
