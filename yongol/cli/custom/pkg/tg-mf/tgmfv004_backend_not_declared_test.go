//ff:func feature=tgmf type=test control=iteration dimension=1
//ff:what TGMFV-004 시험 — session·cache·file 블록 없이 그 패키지를 참조하면 잡고, 블록이 있거나 다른 tangstd 패키지면 넘긴다
package tgmf

import "testing"

func TestTGMFV004(t *testing.T) {
	doc := "# 서식\n\n## tangdown:주제\n- 이 문서는 `forms` 의 `GetForm` 이다\n\n## tangdown:참조\n- `저장소` 는 `%s` 에서 참조한다\n- `응답` 은 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `GetForm` 를 한다면\n  1. {key: \"a\"} 로 `저장소`.`Download` 해서 {body: 맥락[\"body\"]} 에 쓴다\n  2. {body: 맥락[\"body\"]} 로 `응답`.`JSON` 한다\n"
	cases := []struct {
		pkg, block string
		want       int
	}{
		{"tangstd/file", "", 1},
		{"tangstd/file", "file:\n  backend: local\n  local: {root: .}\n", 0},
		{"tangstd/session", "", 1},
		{"tangstd/session", "session:\n  backend: memory\n", 0},
		{"tangstd/cache", "file:\n  backend: local\n  local: {root: .}\n", 1},
		{"tangstd/cache", "cache:\n  backend: postgres\n", 0},
		{"tangstd/auth", "", 0},
	}
	for _, c := range cases {
		src := "=== manifest.yaml\nroles: []\n" + c.block + "=== services/forms/GetForm.md\n" + sprintf(doc, c.pkg)
		if n := countCode(checkSource(t, src), CodeTGMFV004); n != c.want {
			t.Errorf("%s with %q: %d TGMFV-004, want %d", c.pkg, c.block, n, c.want)
		}
	}
}
