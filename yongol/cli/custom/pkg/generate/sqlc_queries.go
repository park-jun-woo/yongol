//ff:func feature=generate type=parser control=iteration dimension=2
//ff:what sqlcQueries — sqlc 출력 폴더의 겹친 import를 정리하고 *Queries의 공개 메서드 이름(쿼리)을 모은다
package generate

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
)

// sqlcQueries returns, sorted, the exported methods on *Queries that sqlc
// generated in dir: one per query (WithTx excluded). It first drops the
// repeated imports sqlc can write (dedupeImports), so the package builds.
func sqlcQueries(dir string) ([]string, error) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, file := range files {
		if err := dedupeImports(file); err != nil {
			return nil, err
		}
	}
	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, p := range pkgs {
		for _, f := range p.Files {
			names = append(names, queriesMethods(f)...)
		}
	}
	sort.Strings(names)
	return names, nil
}
