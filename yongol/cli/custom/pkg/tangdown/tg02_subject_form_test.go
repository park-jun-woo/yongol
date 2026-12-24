//ff:func feature=tangdown type=test control=sequence
//ff:what tg02SubjectForm — 자원 주제가 snake_case 아님, 흐름 주제가 PascalCase 아님을 주제 줄에서 찾는다
package tangdown

import "testing"

func TestTg02SubjectForm(t *testing.T) {
	d := mustDoc(t, "services/Jobs.md", KindResource, ruleResourceDoc("Jobs", ruleMinCase))
	got := tg02SubjectForm(d)
	expectLines(t, got, 4)
	ruleMessage(t, got, `resource subject "Jobs" is not a table key`)

	d = mustDoc(t, "services/job/run_job.md", KindFlow, flowDoc("run_job", ruleMinCase))
	got = tg02SubjectForm(d)
	expectLines(t, got, 4)
	ruleMessage(t, got, `flow subject "run_job" is not a PascalCase operation name`)

	expectLines(t, tg02SubjectForm(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", ruleMinCase))))
	ruleClean(t, tg02SubjectForm)
}
