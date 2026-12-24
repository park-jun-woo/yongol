//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.opDiags — op 문서의 message 루트(YGV-036)와 발행 명세 대조(YGV-039: 글자 아닌 토픽, 명세 밖 토픽, 객체 아닌 payload, 키 불일치, 발행하지 않은 명세)를 찾고 맞는 발행은 넘긴다
package tangdown

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestDocumentOpDiags(t *testing.T) {
	d := mustDoc(t, "services/a/Run.md", KindFlow, flowDoc("Run", "## tangdown:업무\n"+ // 15
		"- `Run` 을 한다면\n"+ // 16
		"  1. {id: 맥락[\"message\"][\"x\"]} 로 `외부`.`Log` 한다\n"+ // 17
		"  2. {topic: 맥락[\"request\"][\"t\"], payload: {a: 1}} 로 `큐`.`Publish` 한다\n"+ // 18
		"  3. {topic: \"other\", payload: {a: 1}} 로 `큐`.`Publish` 한다\n"+ // 19
		"  4. {topic: \"job.done\", payload: \"x\"} 로 `큐`.`Publish` 한다\n"+ // 20
		"  5. {topic: \"job.done\", payload: {job-id: 1}} 로 `큐`.`Publish` 한다\n"+ // 21
		"  6. {topic: \"job.done\", payload: {job-id: 1, extra: 2}} 로 `큐`.`Publish` 한다\n")) // 22
	op := features.Op{OperationID: "Run", Publish: []features.Publish{
		{Topic: "job.done", Message: map[string]string{"job_id": "int64"}},
		{Topic: "never.sent"},
	}}
	got := d.opDiags(op)
	want := []struct {
		code string
		line int
		msg  string
	}{
		{CodeHandlerRoot, 17, `op "Run" reads message (in argument of "외부.Log")`},
		{CodePublishSpec, 18, "is not a string literal"},
		{CodePublishSpec, 19, `topic "other" is not in the publish list`},
		{CodePublishSpec, 20, `payload of "job.done" has keys {}, but the message of the publish has {job-id}`},
		{CodePublishSpec, 22, `payload of "job.done" has keys {extra, job-id}`},
		{CodePublishSpec, 16, `op "Run" lists publish "never.sent" in features, but its endpoint never publishes it`},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d diags %v", len(got), got)
	}
	for i, w := range want {
		if got[i].Code != w.code || got[i].Pos.Line != w.line || !strings.Contains(got[i].Message, w.msg) || got[i].Advice == "" {
			t.Errorf("diag %d = %+v, want %s line %d %q", i, got[i], w.code, w.line, w.msg)
		}
	}
}
