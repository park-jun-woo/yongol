//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what pageRoleFindings — 페이지 뿌리에 직접 쓴 data-roles 값 중 역할 어휘에 없는 것을 찾는다(사이트맵에서 받은 값은 사이트맵에서)
package stmf

import (
	"strings"

	"github.com/park-jun-woo/stml"
)

// pageRoleFindings reports the unknown values of the data-roles written on
// the page root, at the attribute value. Roles the page takes from the
// sitemap are reported at the sitemap.
func pageRoleFindings(in *input, p *stml.Page) []finding {
	if p.Root == nil {
		return nil
	}
	var out []finding
	for _, at := range p.Root.Attrs {
		if at.Name != "data-roles" {
			continue
		}
		var roles []string
		for _, r := range strings.Split(at.Value, ",") {
			roles = append(roles, strings.TrimSpace(r))
		}
		out = append(out, roleFindings(in, "page "+p.Name, roles, at.ValuePos)...)
	}
	return out
}
