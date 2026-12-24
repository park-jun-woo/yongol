//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-031 — 다른 디렉터리의 같은 종류 문서 둘이 같은 문서 이름을 쓴다(같은 디렉터리는 tangdown TGV-031)
package tangdown

import (
	"fmt"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// duplicateDocDiags finds a second document of the same kind and document
// name in another directory (YGV-031): an operation has one flow, a table
// one resource document. A repeat within one directory, one TANGDOWN
// package, is tangdown's TGV-031 and is not reported again.
func (s *Set) duplicateDocDiags() []diagnostic.Diagnostic {
	first := map[string]string{}
	var out []diagnostic.Diagnostic
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		key := string(d.Kind) + ":" + d.AST.Subject
		prev, ok := first[key]
		switch {
		case !ok:
			first[key] = d.Path
		case filepath.Dir(prev) != filepath.Dir(d.Path):
			pos, end := d.at(d.AST.SubjectNameSpan)
			out = append(out, diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeDuplicateDoc, Message: fmt.Sprintf("%s subject %q is already used by %s", d.Kind, d.AST.Subject, prev), Advice: "Keep one document per subject"})
		}
	}
	return out
}
