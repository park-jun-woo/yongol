//ff:func feature=features type=test control=sequence
//ff:what decoder.legacyStates — 옛 목록 꼴 states는 목록 자리에 FTP-008(check, parse 단계), 조언에 그 상태들로 쓴 새 꼴(첫 상태가 시작, 빈 목록 = 종료)
package features

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDecoderLegacyStates(t *testing.T) {
	_, diags := Parse("features.yaml", []byte(""+
		"tables:\n"+
		"  posts:\n"+
		"    states: [판매중, &d 거래완료]\n"+
		"  comments:\n"+
		"    states:\n"+
		"      - *d\n"))
	expectDiags(t, diags, "FTP-008 3:13", "FTP-008 6:7")
	d := diags[0]
	if d.Level != diagnostic.LevelCheck || d.Phase != diagnostic.PhaseParse || d.File != "features.yaml" {
		t.Errorf("diagnostic %+v", d)
	}
	expectMessage(t, diags, 0, "tables.posts.states is a list of states; it must map each state to the states it can move to next")
	want := "Write {판매중: [], 거래완료: []} with the initial state first, and list in each [] the states it moves to (from the state diagram); an empty list marks a final state"
	if d.Advice != want || !strings.HasPrefix(diags[1].Advice, "Write {거래완료: []} with") {
		t.Errorf("advice:\n%s\n%s", d.Advice, diags[1].Advice)
	}
}
