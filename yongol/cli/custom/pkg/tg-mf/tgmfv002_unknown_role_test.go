//ff:func feature=tgmf type=test control=iteration dimension=1
//ff:what TGMFV-002 시험 — 어휘 밖 역할 글자를 잡고, 예약 역할·맥락에서 읽은 역할은 넘긴다
package tgmf

import "testing"

func TestTGMFV002(t *testing.T) {
	doc := "# 판매글\n\n## tangdown:주제\n- 이 문서는 `services` 의 `posts` 이다\n\n## tangdown:참조\n- `policy` 는 `tangstd/policy` 에서 참조한다\n\n## tangdown:규칙\n- `역할` 은 {user: 맥락[\"current-claim\"], user-role: 맥락[\"current-claim\"][\"role\"], role: %s} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다\n\n## tangdown:사안\n- `역할 접근` 의 경우에\n  1. `역할` 은 일반 규칙이다\n"
	cases := []struct {
		role string
		want int
	}{{`"staff"`, 1}, {`"member"`, 0}, {`"admin"`, 0}, {`맥락["request"]["role"]`, 0}}
	for _, c := range cases {
		got := checkSource(t, fixture(true, "services/posts.md", sprintf(doc, c.role)))
		if n := countCode(got, CodeTGMFV002); n != c.want {
			t.Errorf("role=%s: %d TGMFV-002, want %d: %v", c.role, n, c.want, got)
		}
	}
}
