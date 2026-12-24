//ff:func feature=tgpg type=util control=iteration dimension=1
//ff:what resourceSubjects — 파싱된 자원 문서의 주제와 위치(주제 이름 범위, 모르면 주제 줄)
package tgpg

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// resourceSubjects returns the subject of every resource document of s
// that parsed, in path order, at the subject name (or, when tangdown gave no
// span, at the subject line).
func resourceSubjects(s *tangdown.Set) []subject {
	var out []subject
	for _, d := range s.Docs {
		if d.Kind != tangdown.KindResource || d.AST == nil {
			continue
		}
		sp := d.AST.SubjectNameSpan
		if sp.Line == 0 {
			sp = d.AST.SubjectSpan
		}
		out = append(out, subject{Name: d.AST.Subject, Pos: diagnostic.Pos{File: d.Path, Line: sp.Line, Col: sp.Col}})
	}
	return out
}
