//go:build ignore

// 지울 파일: tangdown AST가 주제 위치(SubjectSpan)를 주게 되어 블록 오프셋 계산을 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what subjectLine — 주제 문장 블록의 줄을 찾고, 다른 블록뿐이면 0
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/ko"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

func TestSubjectLine(t *testing.T) {
	enc, err := ko.KoCodec{}.Encode([]byte("설명 첫 줄\n\n"+infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n")), "p/things.md")
	if err != nil {
		t.Fatal(err)
	}
	if got := subjectLine(enc); got != 6 {
		t.Errorf("subjectLine = %d, want 6", got)
	}
	other := &doc.Doc{Blocks: []doc.Block{{Kind: doc.SectionBlock, Ref: doc.StmtRef{Sec: sectionSubject}}, {Kind: doc.StmtBlock, Ref: doc.StmtRef{Sec: sectionSubject + 1}}}}
	if got := subjectLine(other); got != 0 {
		t.Errorf("subjectLine without subject = %d, want 0", got)
	}
}
