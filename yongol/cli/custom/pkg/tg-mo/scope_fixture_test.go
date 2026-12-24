//ff:func feature=tgmo type=test-helper control=sequence
//ff:what scopeFixture — 시험용 사안 범위(자원 문서 services/posts.md, 흐름 문서 services/post/GetPost.md와 같은 폴더 Shared.md)
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// scopeFixture parses three documents: the resource document
// services/posts.md (case 행 있음 reads posts, case 위임 judges
// 행 있음), the flow document services/post/Shared.md (case 공유 reads
// posts) and the flow document services/post/GetPost.md with body steps,
// which sees `자원` from .. and `error` from tangstd/errors and has case
// 내 판정 judging `자원`.`행 있음` and case 무관 reading nothing about
// posts. It returns the scope and GetPost.
func scopeFixture(t *testing.T, steps ...string) (caseScope, *tangdown.Document) {
	t.Helper()
	res := parseDoc(t, "services/posts.md", "# 판매글\n\n## tangdown:주제\n- 이 문서는 `services` 의 `posts` 이다\n\n## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `있다` 는 {value: 맥락[\"posts\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `행 있음` 의 경우에\n  1. `있다` 는 일반 규칙이다\n- `위임` 의 경우에\n  1. `넘김` 은 `행 있음` 판정 쓰는 일반 규칙이다\n")
	shared := parseDoc(t, "services/post/Shared.md", "# 공유\n\n## tangdown:주제\n- 이 문서는 `post` 의 `Shared` 이다\n\n## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `있다` 는 {value: 맥락[\"posts\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `공유` 의 경우에\n  1. `있다` 는 일반 규칙이다\n")
	src := "# 조회\n\n## tangdown:주제\n- 이 문서는 `post` 의 `GetPost` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n- `error` 는 `tangstd/errors` 에서 참조한다\n- `response` 는 `tangstd/response` 에서 참조한다\n- `expression` 은 `tangstd/expression` 에서 참조한다\n- `자원` 은 `..` 에서 참조한다\n- `외부` 는 `internal/other` 에서 참조한다\n\n## tangdown:규칙\n- `요청 있음` 은 {value: 맥락[\"request\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `내 판정` 의 경우에\n  1. `넘김` 은 `자원`.`행 있음` 판정 쓰는 일반 규칙이다\n- `무관` 의 경우에\n  1. `요청 있음` 은 일반 규칙이다\n\n## tangdown:업무\n- `GetPost` 를 한다면\n"
	for i, s := range steps {
		src += "  " + string(rune('1'+i)) + ". " + s + "\n"
	}
	flow := parseDoc(t, "services/post/GetPost.md", src)
	return newCaseScope(&tangdown.Set{Docs: []*tangdown.Document{res, shared, flow}}), flow
}
