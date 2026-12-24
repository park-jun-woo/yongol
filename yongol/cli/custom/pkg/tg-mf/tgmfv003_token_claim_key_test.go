//ff:func feature=tgmf type=test control=iteration dimension=1
//ff:what TGMFV-003 시험 — 선언 밖 claims 키를 잡고, 맥락에서 읽은 claims와 auth 없음은 넘긴다
package tgmf

import "testing"

func TestTGMFV003(t *testing.T) {
	doc := "# 로그인 토큰\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `IssueLogin` 이다\n\n## tangdown:참조\n- `인증` 은 `tangstd/auth` 에서 참조한다\n\n## tangdown:업무\n- `IssueLogin` 을 한다면\n  1. {claims: %s} 로 `인증`.`RefreshToken` 해서 {access-token: 맥락[\"token\"]} 에 쓴다\n"
	cases := []struct {
		auth   bool
		claims string
		want   int
	}{{true, `{uid: 맥락["request"]["id"], sid: 1}`, 2}, {true, `{id: 맥락["request"]["id"]}`, 0}, {true, `맥락["claims"]`, 0}, {false, `{uid: 1}`, 0}}
	for _, c := range cases {
		got := checkSource(t, fixture(c.auth, "services/auth/IssueLogin.md", sprintf(doc, c.claims)))
		if n := countCode(got, CodeTGMFV003); n != c.want {
			t.Errorf("auth=%v claims=%s: %d TGMFV-003, want %d: %v", c.auth, c.claims, n, c.want, got)
		}
	}
}
