//ff:func feature=features type=test control=sequence
//ff:what undefinedRefs — 관계 목록에서 tables에 없는 대상마다 path[i]에 발견을 만든다, 있는 대상과 빈 항목은 건너뛴다
package features

import "testing"

func TestUndefinedRefs(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	got := undefinedRefs(doc, "posts", "tables.posts.has_many", []string{"post_images", "", "likes"})
	expectFindings(t, got, "tables.posts.has_many[2]")
	if got[0].Message != `table "posts" refers to "likes", which is not in tables` {
		t.Errorf("message: %q", got[0].Message)
	}
	if got[0].Advice != `Add "likes" to tables or remove the reference` {
		t.Errorf("advice: %q", got[0].Advice)
	}
}
