//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what itemRoleFindings — 사이트맵 항목과 그 자식 항목의 data-roles 값 중 역할 어휘에 없는 것을 찾는다
package stmf

import "github.com/park-jun-woo/stml"

// itemRoleFindings reports the unknown data-roles values of items and of
// their children.
func itemRoleFindings(in *input, items []*stml.SitemapItem) []finding {
	var out []finding
	for _, it := range items {
		out = append(out, roleFindings(in, "sitemap item "+it.Label, it.Roles, it.Pos)...)
		out = append(out, itemRoleFindings(in, it.Children)...)
	}
	return out
}
