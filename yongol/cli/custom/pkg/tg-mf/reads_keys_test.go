//ff:func feature=tgmf type=test control=iteration dimension=1
//ff:what TGMFV-001과 API 키 — scopes·api-key-id는 키를 받는 업무의 문서와, 그런 업무가 있는 app의 자원 문서에서만 읽는다
package tgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestReadsKeys(t *testing.T) {
	const (
		flow = "# 판매글\n\n## tangdown:주제\n- 이 문서는 `post` 의 `ListPosts` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n\n## tangdown:업무\n- `ListPosts` 를 한다면\n  1. {owner-id: 맥락[\"current-claim\"][\"%s\"]} 로 `모델`.`PostList` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"
		rule = "# 판매글\n\n## tangdown:주제\n- 이 문서는 `services` 의 `posts` 이다\n\n## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `권한 있음` 은 {value: \"posts:read\", list: 맥락[\"current-claim\"][\"%s\"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다\n\n## tangdown:사안\n- `읽기` 의 경우에\n  1. `권한 있음` 은 일반 규칙이다\n"
	)
	m := parseManifest(t, "roles: []\nbackend:\n  auth:\n    type: jwt\n    user_table: users\n    claims: {ID: 'id:int64'}\n    api_key: {prefix: shop_, table: api_keys}\n").Manifest
	for _, tc := range []struct {
		path, doc, key string
		ops            map[string]bool
		want           int
	}{
		{"services/post/ListPosts.md", flow, "api-key-id", map[string]bool{"ListPosts": true}, 0},
		{"services/post/ListPosts.md", flow, "api-key-id", map[string]bool{"GetPost": true}, 1},
		{"services/post/ListPosts.md", flow, "api-key", map[string]bool{"ListPosts": true}, 1},
		{"services/post/ListPosts.md", flow, "scopes", nil, 1},
		{"services/posts.md", rule, "scopes", map[string]bool{"GetPost": true}, 0},
		{"services/posts.md", rule, "scopes", nil, 1},
	} {
		set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, tc.path, sprintf(tc.doc, tc.key))}}
		if got := Check(set, m, tc.ops); countCode(got, CodeTGMFV001) != tc.want {
			t.Errorf("%s %s with %v: %v, want %d", tc.path, tc.key, tc.ops, got, tc.want)
		}
	}
}
