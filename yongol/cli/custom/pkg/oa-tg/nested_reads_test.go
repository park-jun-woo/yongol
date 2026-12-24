//ff:func feature=oatg type=test control=sequence
//ff:what nestedReads — 리터럴 인자 안의 읽기만(최상위 맥락 인자는 뺀다)
package oatg

import "testing"

func TestNestedReads(t *testing.T) {
	bs := testBound(t, "CreatePost", "{status: 202, body: {a: 맥락[\"request\"][\"title\"]}} 로 `response`.`JSONStatus` 한다",
		"{a: 맥락[\"request\"][\"title\"]} 로 `모델`.`PostCreate` 한다")
	if got := nestedReads(bs[0]); len(got) != 1 || got[0].Name != "title" {
		t.Fatalf("nested: %+v", got)
	}
	if got := nestedReads(bs[1]); got != nil {
		t.Fatalf("top level: %+v", got)
	}
}
