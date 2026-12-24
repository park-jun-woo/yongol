//ff:func feature=oatg type=test control=sequence
//ff:what itemReads — 리터럴 항목 안(중첩 포함)의 두 단계 request·query 맥락 인자만 읽기로
package oatg

import "testing"

func TestItemReads(t *testing.T) {
	bs := testBound(t, "CreatePost", "{status: 202, body: {a: 맥락[\"request\"][\"title\"], b: {c: 맥락[\"query\"][\"tag\"]}, d: 맥락[\"request\"], e: 맥락[\"client\"][\"ip\"]}} 로 `response`.`JSONStatus` 한다")
	body, _ := argNamed(bs[0].Exec.Args, "body")
	got := itemReads(bs[0], body.Items)
	if len(got) != 2 || got[0].Name != "title" || got[1].Root != "query" || got[1].Name != "tag" || got[0].Pos.Line != 11 || got[0].Op.ID != "CreatePost" {
		t.Fatalf("%+v", got)
	}
}
