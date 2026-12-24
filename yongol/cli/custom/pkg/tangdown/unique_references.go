//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what uniqueReferences — 같은 자리에서 같은 경로를 읽는 참조를 하나로(여러 사안이 함께 쓰는 규칙)
package tangdown

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func uniqueReferences(refs []Reference) []Reference {
	type read struct {
		at   diagnostic.Pos
		path string
	}
	seen := map[read]bool{}
	var out []Reference
	for _, r := range refs {
		k := read{r.Pos, strings.Join(r.Steps, "\x00")}
		if !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	return out
}
