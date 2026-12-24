//ff:func feature=tangdown type=test control=sequence
//ff:what tg01SubjectFile — 주제가 파일 이름과 다르면 주제 줄에서, 같으면 0건
package tangdown

import "testing"

func TestTg01SubjectFile(t *testing.T) {
	d := mustDoc(t, "services/workflows.md", KindResource, ruleResourceDoc("jobs", ruleMinCase))
	got := tg01SubjectFile(d)
	expectLines(t, got, 4)
	ruleMessage(t, got, `subject "jobs" differs from the file name "workflows"`)

	d = mustDoc(t, "services/workflow/Run.md", KindFlow, flowDoc("Run", ruleMinCase))
	expectLines(t, tg01SubjectFile(d))
	ruleClean(t, tg01SubjectFile)
}
