//ff:func feature=huoa type=rule control=sequence
//ff:what HUOAV-008 — app에 OpenAPI operation이 있고 Hurl 시험 파일도 있는데 smoke.hurl이 없다
package huoa

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// huoav008NoSmoke reports, at the tests directory, an app whose .hurl
// files include no smoke.hurl while its OpenAPI document has operations.
// HUOAV-007 then has nothing to judge, so no operation is known to be
// called. An app without .hurl files is not checked (Check is not run).
func huoav008NoSmoke(in *input) []finding {
	ctx := tangine.NewContext()
	ctx.Set("smoke", in.Smoke)
	ctx.Set("operations", len(in.Operations))
	ctx.Set("paths", len(in.Paths))
	if score, _ := policy.CheckingHUOAV008(ctx, nil); score <= 0 {
		return nil
	}
	return []finding{{Pos: diagnostic.Pos{File: testsDir(in.Paths)}, Message: fmt.Sprintf("tests has no smoke.hurl: none of the %d OpenAPI operations is known to be called", len(in.Operations)), Advice: "add tests/smoke.hurl with a request for every operation"}}
}
