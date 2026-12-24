//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGL-001 — do 출력 키를 같은 패키지 문서도, 자원 문서도, 응답도 읽지 않는다
package tangdown

import (
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// unreadOutputDiags finds do outputs whose key nobody reads (YGL-001,
// legacy S-62): a key counts as read when a document of the same
// directory (one TANGDOWN package, whose cases the document may use) or any
// resource document (a gate reads the row key) reads it (Set.readKeys).
// It is a lint: the generated backend keeps the context in a map, so a
// dead write builds and runs.
func (s *Set) unreadOutputDiags() []diagnostic.Diagnostic {
	byDir, resource := s.readKeys()
	level, _ := diagnostic.CodeLevel(CodeUnreadOutput)
	var out []diagnostic.Diagnostic
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		read := map[string]bool{}
		for k := range resource {
			read[k] = resource[k] || byDir[filepath.Dir(d.Path)][k]
		}
		for _, f := range d.unreadOutputs(read) {
			pos, end := d.at(f.At)
			out = append(out, diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: level, Code: CodeUnreadOutput, Message: f.Message, Advice: f.Advice})
		}
	}
	return out
}
