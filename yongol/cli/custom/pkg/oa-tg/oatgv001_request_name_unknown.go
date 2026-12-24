//ff:func feature=oatg type=rule control=iteration dimension=2
//ff:what OATGV-001 — op 문서가 읽는 request·query 둘째 단계가 그 op의 매개변수·요청 본문 속성이 아니다(본문 속성이 열려 있으면 request는 건너뛴다)
package oatg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oatgv001RequestNameUnknown reports each request or query read whose
// name (fold) is not one the generated bridge fills for its operation:
// request holds every parameter and the body names, query the
// parameters that are not path parameters. A request read is not
// reported when the body names are not known in full (bodyNames).
func oatgv001RequestNameUnknown(in *input) []finding {
	var out []finding
	for _, e := range in.Endpoints {
		names := inputNames(*e.Op)
		keys := foldedNames(names)
		for _, n := range names {
			ctx := tangine.NewContext()
			ctx.Set("name", fold(n))
			ctx.Set("rawName", n)
			ctx.Set("names", keys)
			ctx.Set("root", rootRequest)
			ctx.Set("closed", true)
			ctx.Set("declaration", true)
			ctx.Set("catalog", in.Catalogs[e.Op.ID])
			if score, _ := policy.CheckingOATGV001(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: e.Pos, Message: fmt.Sprintf("%s reserves request.catalog for diagnostics", opLabel(*e.Op)), Advice: "rename the conflicting parameter or body property"})
			break
		}
	}
	for _, r := range in.Reads {
		names := paramNames(*r.Op, r.Root == rootRequest)
		what := "a query, header or cookie parameter"
		closed := true
		if r.Root == rootRequest {
			body, ok := bodyNames(r.Op.Op)
			names, closed, what = append(names, body...), ok, "a parameter or request body property"
		}
		ctx := tangine.NewContext()
		ctx.Set("name", fold(r.Name))
		ctx.Set("rawName", r.Name)
		ctx.Set("names", foldedNames(names))
		ctx.Set("root", r.Root)
		ctx.Set("closed", closed)
		ctx.Set("declaration", false)
		ctx.Set("catalog", in.Catalogs[r.Op.ID])
		if score, _ := policy.CheckingOATGV001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: r.Pos,
			Message: fmt.Sprintf("%s %q is not %s of %s", r.Root, r.Name, what, opLabel(*r.Op)),
			Advice:  fmt.Sprintf("%s of this operation holds %v", r.Root, names)})
	}
	return out
}
