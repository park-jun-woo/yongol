//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what CheckApps — app 간 Go 명령의 출력 디렉터리 충돌 확인
package opencli

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func CheckApps(docs []*Document) []diagnostic.Diagnostic {
	seen := map[string]string{}
	var out []diagnostic.Diagnostic
	for _, doc := range docs {
		key := strings.ToLower(doc.Info.Binary)
		ctx := tangine.NewContext()
		ctx.Set("owners", seen)
		ctx.Set("binary", key)
		if score, _ := policy.CheckingOCV002(ctx, nil); score > 0 {
			other := seen[key]
			out = append(out, issue(doc.Path, CodeBinary, fmt.Sprintf("binary %q already declared in %s", doc.Info.Binary, other)))
			continue
		}
		seen[key] = doc.Path
	}
	return out
}
