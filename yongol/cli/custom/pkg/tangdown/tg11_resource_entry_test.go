//ff:func feature=tangdown type=test control=sequence
//ff:what tg11ResourceEntry — 자원 문서의 업무 줄을 찾고(내부 줄은 YGV-010)  흐름 문서는 넘긴다
package tangdown

import "testing"

func TestTg11ResourceEntry(t *testing.T) {
	body := ruleMinCase + "\n" + // 6-11
		"## tangdown:업무\n" + // 13
		"- `Run` 을 한다면\n" + // 14
		"  1. `단계` 이면 `외부`.`Run` 한다\n\n" + // 15
		"## tangdown:내부\n" + // 17
		"- `job.done` 발생 시\n" + // 18
		"  1. `단계` 이면 `외부`.`Run` 한다\n" // 19
	got := tg11ResourceEntry(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body)))
	expectLines(t, got, 14)
	ruleMessage(t, got, "no endpoints (tangdown:업무)")

	expectLines(t, tg11ResourceEntry(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", body))))
	ruleClean(t, tg11ResourceEntry)
}
