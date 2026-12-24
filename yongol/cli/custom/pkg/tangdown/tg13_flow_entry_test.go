//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what tg13FlowEntry — 흐름 문서의 업무 개수(하나)와 이름을 검사하고 자원 문서·업무 없는 문서(사안 전용, 내부 줄만)는 넘긴다
package tangdown

import "testing"

func TestTg13FlowEntry(t *testing.T) {
	expectLines(t, tg13FlowEntry(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", minCase))))
	// minCase fills lines 15-20; the entry section starts at line 22, its
	// first item at line 23.
	cases := []struct {
		name  string
		entry string
		lines []int
		msgs  []string
	}{
		{"cases-only document", "", nil, nil},
		{"endpoint and internal", "## tangdown:업무\n- `Run` 을 한다면\n  1. `단계` 이면 `외부`.`Send` 한다\n\n## tangdown:내부\n- `job.done` 발생 시\n  1. `단계` 이면 한 번만 `외부`.`Send` 한다\n", nil, nil},
		{"two endpoints", "## tangdown:업무\n- `Run` 을 한다면\n  1. `단계` 이면 `외부`.`Send` 한다\n- `Other` 를 한다면\n  1. `단계` 이면 `외부`.`Send` 한다\n", []int{4}, []string{"exactly one tangdown:업무 endpoint; it has 2"}},
		{"endpoint name", "## tangdown:업무\n- `Other` 를 한다면\n  1. `단계` 이면 `외부`.`Send` 한다\n", []int{23}, []string{`endpoint "Other" must be named after the subject "Run"`}},
		{"endpoint ok", "## tangdown:업무\n- `Run` 을 한다면\n  1. `단계` 이면 `외부`.`Send` 한다\n", nil, nil},
		{"internal only (YGV-010)", "## tangdown:내부\n- `job.done` 발생 시\n  1. `단계` 이면 한 번만 `외부`.`Send` 한다\n", nil, nil},
	}
	for _, c := range cases {
		got := tg13FlowEntry(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", minCase+"\n"+c.entry)))
		if len(got) != len(c.lines) {
			t.Errorf("%s: got %+v, want lines %v", c.name, got, c.lines)
			continue
		}
		expectLines(t, got, c.lines...)
		ruleMessage(t, got, c.msgs...)
	}
	ruleClean(t, tg13FlowEntry)
}
