//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what uses — 모든 문서가 읽는 request·query(규칙·근거·requires·do 인자, op 문서 do 인자의 리터럴 안 포함, 루트 통째는 빈 이름)
package oatg

import (
	"path"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// uses returns every read of the request or query root, one or two steps,
// by any parsed document of set (set.References: rule arguments and
// grounds, requires, top-level do arguments), and the reads inside the
// object and array literal arguments of the operation documents'
// endpoints (itemUses). A flow document's reads are bound to the
// operation of byID named after its subject, other documents' to none.
// A whole root has the name "".
func uses(set *tangdown.Set, byID map[string]*operation) []use {
	var out []use
	for _, r := range set.References() {
		if len(r.Steps) == 0 || len(r.Steps) > 2 || !isRequestRoot(r.Steps[0]) {
			continue
		}
		u := use{Kind: r.Kind, Dir: path.Dir(r.Pos.File), Site: r.Site, Name: r.Steps[len(r.Steps)-1]}
		if r.Kind == tangdown.KindFlow {
			u.Op = byID[r.Doc]
		}
		if len(r.Steps) == 1 {
			u.Name = ""
		}
		out = append(out, u)
	}
	for _, b := range boundExecs(set, byID) {
		for _, a := range b.Exec.Args {
			out = append(out, itemUses(b, a.Items)...)
		}
	}
	return out
}
