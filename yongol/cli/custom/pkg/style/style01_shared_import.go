//ff:func feature=style type=rule control=iteration dimension=1
//ff:what CSV-001 — 앱 시트는 @import "tailwindcss" 하나만, 맨 앞에 둔다
package style

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// style01SharedImport: the app's sheet starts with `@import "tailwindcss";`
// and imports nothing else (other files would bring CSS the subset does
// not read).
func style01SharedImport(set *Set) []finding {
	s := set.Shared
	if s == nil {
		return nil
	}
	if judge(policy.CheckingCSV001, map[string]any{"count": len(s.Imports), "inspectPath": false}) {
		return []finding{{Pos: diagnostic.Pos{File: s.File}, Message: "the app's sheet does not import tailwindcss", Advice: `start the sheet with @import "tailwindcss";`}}
	}
	var out []finding
	for i, im := range s.Imports {
		if judge(policy.CheckingCSV001, map[string]any{"index": i, "path": im.Path, "inspectPath": true}) {
			out = append(out, finding{Pos: im.Pos, Message: "the app's sheet imports " + strconv.Quote(im.Path), Advice: `the app's sheet has one @import "tailwindcss"; and nothing else`})
		}
	}
	if judge(policy.CheckingCSV001, map[string]any{
		"first":       firstStatement(s, s.Imports[0].Pos),
		"inspectPath": false,
	}) {
		out = append(out, finding{Pos: s.Imports[0].Pos, Message: "@import is not the first statement", Advice: "CSS ignores an @import after other rules; move it to the top"})
	}
	return out
}
