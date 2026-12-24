//ff:func feature=stmf type=rule control=iteration dimension=2
//ff:what STMFV-002 — 사이트맵 블록·항목이나 페이지 뿌리의 data-roles 값이 manifest 역할 어휘(루트 roles + 예약 역할)에 없다
package stmf

// stmfv002UnknownRole reports every data-roles value of a sitemap block or
// item and of a page root (written on the root itself) that is no role of
// the manifest: the generated guard and menu compare the role claim with
// it literally, so a misspelled role shuts every user out.
func stmfv002UnknownRole(in *input) []finding {
	var out []finding
	for _, a := range in.Apps {
		if a.Site.Sitemap != nil {
			for _, b := range a.Site.Sitemap.Blocks {
				out = append(out, roleFindings(in, "sitemap block", b.Roles, b.Pos)...)
				out = append(out, itemRoleFindings(in, b.Items)...)
			}
		}
		for _, p := range a.Site.Pages {
			out = append(out, pageRoleFindings(in, p)...)
		}
	}
	return out
}
