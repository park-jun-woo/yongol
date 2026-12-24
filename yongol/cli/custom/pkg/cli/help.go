//ff:func feature=cli type=util control=sequence
//ff:what Help — 선택한 도움말이나 명세 문서를 출력한다
package cli

import (
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func Help(ctx tangine.Context, b tangine.Backing) error {
	s, err := targetSSOT(ctx, b)
	if err != nil {
		return err
	}
	printSSOTHelp(os.Stdout, s)
	return nil
}
