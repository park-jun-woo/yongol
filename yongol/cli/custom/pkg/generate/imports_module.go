//ff:func feature=generate type=util control=iteration dimension=1
//ff:what importsModule — import 경로 가운데 그 모듈의 패키지가 있는지
package generate

import "strings"

// importsModule reports whether imports holds a package of the module path.
func importsModule(imports map[string]bool, path string) bool {
	for p := range imports {
		if p == path || strings.HasPrefix(p, path+"/") {
			return true
		}
	}
	return false
}
