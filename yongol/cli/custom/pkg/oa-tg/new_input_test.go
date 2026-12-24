//ff:func feature=oatg type=test control=sequence
//ff:what newInput — operation, 응답 do, 거절 do, 최상위·중첩 request·query 읽기, op 업무, 모든 문서 읽기를 모두 펼친다
package oatg

import "testing"

func TestNewInput(t *testing.T) {
	in := testInput(t, "CreatePost",
		"{code: 409, message: \"x\"} 로 `error`.`Response` 한다",
		"{a: 맥락[\"request\"][\"title\"]} 로 `모델`.`PostCreate` 한다",
		"{status: 202, body: {a: 맥락[\"query\"][\"tag\"]}} 로 `response`.`JSONStatus` 한다")
	if len(in.Operations) != 4 || len(in.Rejects) != 1 || len(in.Answers) != 1 || len(in.Reads) != 2 || len(in.Endpoints) != 1 || len(in.Uses) != 2 {
		t.Fatalf("%+v", in)
	}
	if in.Answers[0].Op != &in.Operations[1] {
		t.Fatal("answer is not bound to the input's operation")
	}
}
