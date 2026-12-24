//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what resolveQualifier — 열 한정자(t.col의 t)가 가리키는 문장의 테이블 참조(별칭, 없으면 이름)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// resolveQualifier returns the reference of refs that the qualifier q
// names: its alias, or its name when it has no alias. ok is false when
// none does (a subquery alias or an outer reference).
func resolveQualifier(refs []schema.TableRef, q string) (schema.TableRef, bool) {
	for _, r := range refs {
		if r.Alias == q || (r.Alias == "" && r.Name == q) {
			return r, true
		}
	}
	return schema.TableRef{}, false
}
