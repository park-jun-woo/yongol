//ff:func feature=cli type=util control=sequence
//ff:what unreadHosts — app 범위에 AsyncAPI 진단이 있어 내용을 알 수 없는 내장 참조(yongol/async). 없으면 빈 목록
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// unreadHosts lists the built-in packages whose functions cannot be known
// because the document they come from has a check-level diagnostic in
// scope: a missing yongol/async would only repeat it.
func unreadHosts(scope []diagnostic.Diagnostic) []string {
	if generableFor(scope, "AA") {
		return nil
	}
	return []string{tangdown.PathAsync}
}
