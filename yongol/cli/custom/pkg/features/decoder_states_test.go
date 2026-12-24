//ff:func feature=features type=test control=sequence
//ff:what decoder.states — 상태 맵을 적힌 순서대로 읽고(null·[]은 종료 상태) 키·항목 위치를 적으며, 맵이 아니면 FTP-004, 옛 목록은 FTP-008, 중복·병합·키 타입은 키 진단
package features

import (
	"strings"
	"testing"
)

func TestDecoderStates(t *testing.T) {
	doc := mustParse(t, ""+
		"tables:\n"+
		"  posts:\n"+
		"    states:\n"+
		"      판매중: [예약중]\n"+
		"      예약중:\n"+
		"        - 판매중\n"+
		"        - 거래완료\n"+
		"      거래완료:\n"+
		"  tags:\n"+
		"    states: {}\n")
	s := doc.Tables["posts"].States
	if len(s) != 3 || s[0].Name != "판매중" || s[0].Next[0] != "예약중" || s[1].Name != "예약중" || len(s[1].Next) != 2 || s[2].Name != "거래완료" || s[2].Next != nil {
		t.Errorf("states: %+v", s)
	}
	if tags := doc.Tables["tags"].States; tags == nil || len(tags) != 0 {
		t.Errorf("empty mapping: %#v", tags)
	}
	expectPos(t, doc.Source, "tables.posts.states", 3, 5)
	expectPos(t, doc.Source, "tables.posts.states.판매중", 4, 7)
	expectPos(t, doc.Source, "tables.posts.states.예약중[1]", 7, 11)
	expectPos(t, doc.Source, "tables.posts.states.거래완료", 8, 7)

	doc, diags := Parse("features.yaml", []byte(""+
		"tables:\n"+
		"  a: {states: x}\n"+
		"  b: {states: {s: [t], s: [], 1: [], t: u, u: [2], <<: {v: []}}}\n"+
		"  c: {states: [x, y]}\n"))
	expectDiags(t, diags, "FTP-004 2:15", "FTP-005 3:24", "FTP-004 3:31", "FTP-004 3:41", "FTP-004 3:48", "FTP-007 3:52", "FTP-008 4:15")
	expectMessage(t, diags, 0, `tables.a.states must be a mapping from each state to its next states, got !!str "x"`)
	expectMessage(t, diags, 3, `tables.b.states.t must be a list, got !!str "u"`)
	b := doc.Tables["b"].States
	if len(b) != 3 || b[0].Name != "s" || b[0].Next[0] != "t" || b[1].Name != "t" || b[1].Next != nil || b[2].Name != "u" || b[2].Next[0] != "" {
		t.Errorf("what could be read must be kept, first key wins: %+v", b)
	}
	if doc.Tables["a"].States != nil || doc.Tables["c"].States != nil {
		t.Errorf("unreadable states must stay nil: %+v", doc.Tables)
	}
	if !strings.Contains(diags[6].Message, "tables.c.states is a list of states") {
		t.Errorf("legacy: %s", diags[6].Message)
	}
}
