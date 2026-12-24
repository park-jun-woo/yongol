//ff:func feature=tgmf type=test control=iteration dimension=1
//ff:what TGMFV-001 시험 — 객체 안 경로도 잡고, 선언한 키와 auth 없음은 넘긴다
package tgmf

import "testing"

func TestTGMFV001(t *testing.T) {
	doc := "# 판매글\n\n## tangdown:주제\n- 이 문서는 `services` 의 `posts` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n\n## tangdown:업무\n- `ListPosts` 를 한다면\n  1. {filter: {owner-id: 맥락[\"current-claim\"][\"%s\"]}} 로 `모델`.`PostList` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"
	cases := []struct {
		auth bool
		key  string
		want int
	}{{true, "uid", 1}, {true, "id", 0}, {false, "uid", 0}}
	for _, c := range cases {
		got := checkSource(t, fixture(c.auth, "services/post/ListPosts.md", sprintf(doc, c.key)))
		if n := countCode(got, CodeTGMFV001); n != c.want {
			t.Errorf("auth=%v key=%s: %d TGMFV-001, want %d: %v", c.auth, c.key, n, c.want, got)
		}
	}
}
