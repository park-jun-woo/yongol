//ff:func feature=generate type=util control=iteration dimension=1
//ff:what groupDocs — services 아래 TANGDOWN 문서를 디렉터리(services 기준 슬래시 경로, 루트는 ".")별로 묶는다
package generate

import (
	"path"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// groupDocs groups docs by their directory relative to services, as a
// slash path ("." for the services folder itself): each directory is one
// TANGDOWN package.
func groupDocs(docs []*tangdown.Document, services string) (map[string][]*tangdown.Document, error) {
	groups := map[string][]*tangdown.Document{}
	for _, d := range docs {
		source := d.Path
		if d.MountedDir != "" {
			source = filepath.Join(d.MountedDir, filepath.Base(d.Path))
		}
		rel, err := filepath.Rel(services, source)
		if err != nil {
			return nil, err
		}
		dir := path.Dir(filepath.ToSlash(rel))
		groups[dir] = append(groups[dir], d)
	}
	return groups, nil
}
