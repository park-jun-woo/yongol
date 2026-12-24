//ff:func feature=tgpg type=test control=sequence
//ff:what 전이가 보는 상태 열이 표에 없으면(구 XDM-27) TGPGV-003 하나만 난다 — TGPGV-002는 그 전이를 건너뛴다
package tgpg

import "testing"

// TestTransitionColumnNotInTable pins that a transition whose from-state
// rule reads a state column its table does not have (legacy XDM-27) is
// reported once, by TGPGV-003 at the rule argument's path, and that
// TGPGV-002 does not judge it: no separate rule is needed.
func TestTransitionColumnNotInTable(t *testing.T) {
	src := "=== services/posts.md\n" +
		"# 판매글\n\n" +
		"## tangdown:주제\n- 이 문서는 `services` 의 `posts` 이다\n\n" +
		"## tangdown:참조\n- `state` 는 `tangstd/state` 에서 참조한다\n\n" +
		"## tangdown:규칙\n- `작성 중` 은 {from: \"draft\", current-state: 맥락[\"posts\"][\"state\"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다\n\n" +
		"## tangdown:사안\n- `draft → published` 의 경우에\n  1. `posts` 는 필수다\n  2. `작성 중` 은 일반 규칙이다\n" +
		"=== dbs/main/posts.sql\n" +
		"CREATE TABLE posts (\n    id BIGINT PRIMARY KEY,\n    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published'))\n);\n"
	got := checkSource(t, src)
	if len(got) != 1 || got[0].Code != CodeTGPGV003 {
		t.Fatalf("want one TGPGV-003: %+v", got)
	}
}
