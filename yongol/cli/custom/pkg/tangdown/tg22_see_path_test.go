//ff:func feature=tangdown type=test control=sequence
//ff:what tg22SeePath — 알 수 없는 참조 경로(없어진 yongol/flow·yongol/reject·yongol/queue·yongol/auth, 잘못된 internal/ 포함), 자원 문서의 .. 참조와 흐름 문서의 옛 ../<table> 참조 줄을 찾고, 내장·Go 패키지 논리 경로(모듈 아래 pkg/ext, tangdown/types)·internal/<경로>·흐름 문서의 ..는 받는다
package tangdown

import (
	"strings"
	"testing"
)

func TestTg22SeePath(t *testing.T) {
	body := "## tangdown:참조\n" + // 6
		"- `외부` 는 `pkg/ext` 에서 참조한다\n" + // 7
		"- `형` 은 `tangdown/types` 에서 참조한다\n" + // 8
		"- `자원` 은 `..` 에서 참조한다\n" + // 9
		"- `흐름` 은 `yongol/flow` 에서 참조한다\n" + // 10
		"- `거절` 은 `yongol/reject` 에서 참조한다\n" + // 11
		"- `큐` 는 `yongol/queue` 에서 참조한다\n" + // 12
		"- `결제` 는 `internal/pay` 에서 참조한다\n" + // 13
		"- `빈곳` 은 `internal/` 에서 참조한다\n" + // 14
		"- `인증` 은 `yongol/auth` 에서 참조한다\n" + // 15
		"- `모델` 은 `yongol/model` 에서 참조한다\n\n" + // 16
		minCase
	got := tg22SeePath(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body)))
	expectLines(t, got, 9, 10, 11, 12, 14, 15)
	ruleMessage(t, got, `reference path ".." of "자원"`, `reference path "yongol/flow" of "흐름"`, `reference path "yongol/reject" of "거절"`, `reference path "yongol/queue" of "큐"`, `reference path "internal/" of "빈곳"`, `reference path "yongol/auth" of "인증"`)

	// Relative references name directories.
	expectLines(t, tg22SeePath(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", minCase))))
	old := strings.Replace(flowDoc("Run", minCase), "`자원` 은 `..` 에서", "`자원` 은 `../things` 에서", 1)
	expectLines(t, tg22SeePath(mustDoc(t, "services/x/Run.md", KindFlow, old)))
	ruleClean(t, tg22SeePath)
}
