//ff:func feature=manifest type=rule control=iteration dimension=3
//ff:what md12AppDomains — <app>.domains가 빈 목록이거나, 값이 비었거나 소문자 호스트 이름 꼴이 아니다
package manifest

import (
	"strconv"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md12AppDomains finds an app domains list that is written but empty, and
// every entry that is not a lower-case host name (hostNameProblem): the
// list names the hosts the app answers, so a port, scheme, path or
// wildcard does not belong there.
func md12AppDomains(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		a := mdApp(in.m.Apps[n])
		if a.Domains == nil {
			continue
		}
		// An explicitly empty list has one observation at the list itself.
		for i := range max(1, len(a.Domains)) {
			var h string
			if len(a.Domains) > 0 {
				h = a.Domains[i]
			}
			longest := 0
			for _, label := range strings.Split(h, ".") {
				longest = max(longest, len(label))
			}
			if !manifestCase(policy.CheckingMFV069, map[string]any{"domains": a.Domains, "host": h, "size": len(h), "longest": longest}) {
				if len(a.Domains) == 0 {
					out = append(out, Finding{Path: n + ".domains", Message: "app " + quote(n) + " domains is an empty list; list the host names it answers or remove the key"})
					continue
				}
				why := hostNameProblem(h)
				out = append(out, Finding{Path: n + ".domains[" + strconv.Itoa(i) + "]", Message: "app " + quote(n) + " domain " + quote(h) + " " + why})
			}
		}
	}
	return out
}
