//ff:func feature=features type=test control=sequence
//ff:what FTV-031 — 목록 path의 자리·개수·문 중복과, 복합에서 HTTP 전용 규칙이 HTTP path에만 도는지, 빈 항목의 FTV-008
package features

import (
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFt43PathList(t *testing.T) {
	doc := mustParse(t, `features:
  - id: a
    name: A
    desc: a
    ops:
      - {op: Both, path: [GET /a, tool a], desc: a, data: {t: C}}
      - {op: One, path: [GET /b], desc: a}
      - {op: None, path: [], desc: a}
      - {op: Twice, path: [GET /c, tool c, GET /d], desc: a}
      - {op: Hollow, path: ["", tool e], desc: a}
      - {op: Again, path: [tool a, GET /a], desc: a}
      - {op: Bad, path: [FETCH /f, tool f], desc: a}
      - {op: Cli, path: tool g, desc: a, data: {t: C}}
`)
	expectFindings(t, ft43PathList(doc), "features[0].ops[0].path", "features[0].ops[1].path", "features[0].ops[2].path", "features[0].ops[3].path", "features[0].ops[4].path", "features[0].ops[5].path", "features[0].ops[6].path")
	expectFindings(t, ft05PathFormat(doc), "features[0].ops[5].path", "features[0].ops[6].path", "features[0].ops[7].path")

	doc.Mode = ModeMixed
	got := ft43PathList(doc)
	expectFindings(t, got, "features[0].ops[1].path", "features[0].ops[2].path", "features[0].ops[3].path[2]")
	if !strings.Contains(got[0].Message, "fewer than two paths (1)") || !strings.Contains(got[2].Message, `two http paths, "GET /c" and "GET /d"`) {
		t.Errorf("messages: %v", got)
	}
	expectFindings(t, ft05PathFormat(doc), "features[0].ops[6].path[0]")
	expectFindings(t, ft02DuplicateRoute(doc), "features[0].ops[5].path[1]")
	expectFindings(t, ft25GetWrites(doc), "features[0].ops[0].data.t")
	three := mustParse(t, `features:
  - id: a
    name: A
    desc: a
    ops:
      - {op: All, path: [GET /a, tool a, RECEIVE /ws], desc: a}
      - {op: Shared, path: RECEIVE /ws, desc: a}
      - {op: Two, path: [RECEIVE /ws, RECEIVE /other], desc: a}
`)
	three.Mode = ModeMixed
	expectFindings(t, ft43PathList(three), "features[0].ops[2].path[1]")
	expectFindings(t, ft02DuplicateRoute(three))
	expectFindings(t, ft05PathFormat(three))
	if ds := Check(doc); !slices.ContainsFunc(ds, func(d diagnostic.Diagnostic) bool { return d.Code == CodeFTV008 && d.Line == 10 }) {
		t.Errorf("an empty path of a list must be FTV-008: %v", ds)
	}
}
