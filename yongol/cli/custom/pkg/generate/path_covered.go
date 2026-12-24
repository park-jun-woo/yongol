//ff:func feature=generate type=rule control=iteration dimension=1
//ff:what pathCovered — 정규화 경로와 상위 경로별 관측값을 PGL-003에 전달한다
package generate

import (
	"path/filepath"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func pathCovered(dir string, paths []string) bool {
	queries := make([]string, 0, len(paths))
	for _, p := range paths {
		p = filepath.ToSlash(filepath.Clean(p))
		queries = append(queries, p)
	}
	// Enumerate ancestors independently of the query list. The case decides
	// whether the root, directory or an ancestor permits coverage.
	parent := dir
	for {
		i := strings.LastIndexByte(parent, '/')
		if i >= 0 {
			parent = parent[:i]
		}
		ctx := tangine.NewContext()
		ctx.Set("directory", dir)
		ctx.Set("queries", queries)
		ctx.Set("parent", parent)
		if score, _ := policy.CheckingPGL003(ctx, nil); score <= 0 {
			return true
		}
		if !strings.Contains(parent, "/") {
			return false
		}
	}
}
