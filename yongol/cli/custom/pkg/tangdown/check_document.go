//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what CheckDocument — 앱의 서비스 경계를 벗어나는 상대 참조와 외부 공개 패키지 호출을 확인한다
package tangdown

import (
	"path/filepath"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckDocument enforces the app boundary. TANGDOWN validates the package in Check.
func CheckDocument(d *Document) []diagnostic.Diagnostic {
	if d.AST == nil || d.servicesRoot == "" {
		return nil
	}
	var out []diagnostic.Diagnostic
	external := *d.AST
	external.Sees = nil
	for _, ref := range d.AST.Sees {
		domain, _, _ := strings.Cut(ref.Package, "/")
		if strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") {
			external.Sees = append(external.Sees, ref)
			continue
		}
		dest := filepath.Join(filepath.Dir(d.Path), filepath.FromSlash(ref.Package))
		rel, err := filepath.Rel(d.servicesRoot, dest)
		if !judge(policy.CheckingYGV020, map[string]any{
			"class":    pathClass(ref.Package),
			"resolved": err == nil,
			"local":    filepath.IsLocal(rel),
		}) {
			continue
		}
		pos, end := d.at(orLine(ref.PackageSpan, ref.Line))
		out = append(out, diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeSeePath, Message: "relative TANGDOWN reference outside services/", Advice: "Reference a package inside the app services/ directory."})
	}
	if len(external.Sees) > 0 {
		if err := gen.CheckFuncs(&external); err != nil {
			list, _ := diag.FromError(err)
			for _, x := range list {
				out = append(out, tangdownDiag(x, d.Source, diagnostic.PhaseValidate))
			}
		}
	}
	return out
}
