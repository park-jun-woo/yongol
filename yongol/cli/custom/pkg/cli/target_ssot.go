//ff:func feature=cli type=util control=sequence
//ff:what targetSSOT — 명세 이름을 해당 검사기와 문서에 연결한다
package cli

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func targetSSOT(ctx tangine.Context, b tangine.Backing) (*ssot, error) {
	name, err := tangine.Arg[string](ctx, b, "name")
	if err != nil {
		return nil, err
	}
	s := findSSOT(name)
	if s == nil {
		return nil, usageErr(CodeUnknownCommand, fmt.Sprintf("yongl: unknown SSOT %q", name))
	}
	return s, nil
}
