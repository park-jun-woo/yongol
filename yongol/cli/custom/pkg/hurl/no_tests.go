//ff:func feature=hurl type=rule control=iteration dimension=1
//ff:what noTests — .hurl 파일이 하나도 없는 tests 폴더면 HUL-001(폴더를 읽지 못했으면 HUP-001 몫이라 없음)
package hurl

import (
	policy "github.com/park-jun-woo/yongol/pkg/hurl/internal/hurl"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// noTests reports HUL-001 at dir when files, the .hurl files found under
// it, is empty. A directory that could not be read (a HUP-001 in diags)
// is not reported again.
func noTests(dir string, files []string, diags []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var codes []string
	for _, d := range diags {
		codes = append(codes, d.Code)
	}
	ctx := tangine.NewContext()
	ctx.Set("files", files)
	ctx.Set("codes", codes)
	ctx.Set("readCode", CodeRead)
	if score, _ := policy.CheckingHUL001(ctx, nil); score <= 0 {
		return nil
	}
	return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: dir}, Phase: diagnostic.PhaseValidate, Code: CodeNoTests, Level: diagnostic.LevelLint, Message: "tests directory holds no .hurl file", Advice: "add the .hurl tests (at least smoke.hurl), or remove the empty tests directory"}}
}
