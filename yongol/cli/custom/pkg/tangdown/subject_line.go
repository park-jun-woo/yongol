//go:build ignore

// 지울 파일: tangdown AST가 주제 위치(SubjectSpan)를 주게 되어 블록 오프셋 계산을 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what subjectLine — 인코딩 결과의 블록에서 주제 문장이 시작하는 줄을 찾는다
package tangdown

import (
	"bytes"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// sectionSubject is the GEUL section code of tangdown:Subject (1, see
// tangeul/doc.StmtRef).
const sectionSubject = 1

// subjectLine returns the 1-based line where the subject statement starts,
// or 0 when the tiling has none. ast.Document keeps no line for Subject,
// so the statement block's byte offset is used.
func subjectLine(enc *doc.Doc) int {
	for _, b := range enc.Blocks {
		if b.Kind == doc.StmtBlock && b.Ref.Sec == sectionSubject {
			return bytes.Count(enc.Source[:b.Span.Off], []byte("\n")) + 1
		}
	}
	return 0
}
