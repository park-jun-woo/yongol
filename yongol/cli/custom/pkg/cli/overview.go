//ff:func feature=cli type=util control=sequence
//ff:what Overview — 선택한 도움말이나 명세 문서를 출력한다
package cli

import (
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func Overview(ctx tangine.Context, b tangine.Backing) error {
	printHelp(os.Stdout)
	return nil
}
