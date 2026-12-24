//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what md13DomainsUnique — 같은 호스트 이름을 두 번 적었다(한 app 안이든 두 app 사이든)
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md13DomainsUnique finds a host name already listed earlier, in app
// name order then list order: within one app's domains or in another
// app's. A host is answered by one app.
func md13DomainsUnique(in *input) []Finding {
	var out []Finding
	first := map[string]string{}
	for _, n := range sortedKeys(in.m.Apps) {
		for i, h := range mdApp(in.m.Apps[n]).Domains {

			o := first[h]
			if !manifestCase(policy.CheckingMFV070, map[string]any{"owners": first, "host": h}) {
				first[h] = n
				continue
			}
			out = append(out, Finding{Path: n + ".domains[" + strconv.Itoa(i) + "]", Message: "app " + quote(n) + " domain " + quote(h) + " is already listed by app " + quote(o)})
		}
	}
	return out
}
