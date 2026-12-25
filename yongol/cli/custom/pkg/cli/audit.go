//ff:func feature=cli type=util control=sequence
//ff:what Audit — 검사를 통과한 명세와 ROOT의 파일로 감사 JSON을 만들어 요청한 파일에 쓴다
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Audit(ctx tangine.Context, b tangine.Backing) error {
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	out, err := tangine.Arg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	fs, err := tangine.Arg[*yongol.Fullstack](ctx, b, "project")
	if err != nil {
		return err
	}
	return exportAudit(fs, paths, out)
}
