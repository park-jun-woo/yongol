//ff:func feature=mopg type=util control=sequence
//ff:what isCTERef — 테이블 참조가 같은 쿼리의 WITH 멤버인지
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// isCTERef reports whether r names a WITH member of its query (ctes from
// cteNames): an unqualified name a member has.
func isCTERef(r schema.TableRef, ctes map[string]bool) bool {
	return r.Schema == "" && ctes[r.Name]
}
