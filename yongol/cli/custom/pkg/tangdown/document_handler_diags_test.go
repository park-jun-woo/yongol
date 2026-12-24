//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.handlerDiags — 처리기 문서의 요청 루트(YGV-036), 없는 message 필드(YGV-038), 응답 do·응답 출력(YGV-037), 발행(YGV-039)을 찾고 message 필드는 넘긴다
package tangdown

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestDocumentHandlerDiags(t *testing.T) {
	src := "# 시험\n\n## tangdown:주제\n- 이 문서는 `a` 의 `OnDone` 이다\n\n" +
		"## tangdown:참조\n" +
		"- `큐` 는 `tangstd/queue` 에서 참조한다\n" + // 7
		"- `response` 는 `tangstd/response` 에서 참조한다\n" + // 8
		"- `외부` 는 `pkg/ext` 에서 참조한다\n\n" + // 9
		"## tangdown:업무\n" + // 11
		"- `OnDone` 를 한다면\n" + // 12
		"  1. {id: 맥락[\"message\"][\"job-id\"], ip: 맥락[\"client\"][\"ip\"], x: 맥락[\"message\"][\"nope\"], all: 맥락[\"message\"]} 로 `외부`.`Log` 해서 {result: 맥락[\"response\"]} 에 쓴다\n" + // 13
		"  2. {ok: 맥락[\"message\"][\"job-id\"]} 로 `response`.`JSON` 한다\n" + // 14
		"  3. {topic: \"x\", payload: {a: 1}} 로 `큐`.`Publish` 한다\n" + // 15
		"  4. {id: 맥락[\"request\"][\"id\"]} 로 `외부`.`Log` 한다\n" // 16
	d := mustDoc(t, "services/a/OnDone.md", KindFlow, src)
	got := d.handlerDiags(features.Topic{Topic: "job.done", Handle: "OnDone", Message: map[string]string{"job_id": "int64"}})
	want := []struct {
		code string
		line int
		msg  string
	}{
		{CodeHandlerRoot, 13, `handler "OnDone" reads "client" (in argument of "외부.Log")`},
		{CodeMessageField, 13, `message field "nope" (in argument of "외부.Log") is not in the message of topic "job.done" {job-id}`},
		{CodeHandlerRoot, 16, `handler "OnDone" reads "request"`},
		{CodeHandlerResponse, 13, "handler writes a response (외부.Log)"},
		{CodeHandlerResponse, 14, "handler writes a response (response.JSON)"},
		{CodePublishSpec, 15, "handler publishes to the queue"},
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
