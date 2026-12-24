//ff:func feature=tgpg type=test control=iteration dimension=1
//ff:what newInput — 자원 문서의 주제·전이·경로만, 테이블은 이름별로 DB 이름 순
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestNewInput(t *testing.T) {
	flow := "# 조회\n\n## tangdown:주제\n- 이 문서는 `post` 의 `GetPost` 이다\n\n## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `있음` 은 {value: 맥락[\"posts\"][\"x\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `글 있음` 의 경우에\n  1. `있음` 은 일반 규칙이다\n"
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/posts.md", resourceDoc("posts", "posts", "public", "a", "b")), parseDoc(t, "services/post/GetPost.md", flow), {Path: "services/bad.md", Kind: tangdown.KindResource}}}
	in := newInput(set, map[string][]schema.Table{"b": {{Name: "posts", Schema: "b"}}, "a": {{Name: "posts", Schema: "a"}, {Name: "logs"}}})
	if len(in.Subjects) != 1 || len(in.Transitions) != 1 || len(in.Refs) != 3 {
		t.Fatalf("docs: %+v", in)
	}
	for _, r := range in.Refs {
		if r.Kind != tangdown.KindResource {
			t.Errorf("flow ref: %+v", r)
		}
	}
	if ps := in.Tables["posts"]; len(ps) != 2 || ps[0].Schema != "a" || ps[1].Schema != "b" || len(in.Tables["logs"]) != 1 {
		t.Fatalf("tables: %+v", in.Tables)
	}
}
