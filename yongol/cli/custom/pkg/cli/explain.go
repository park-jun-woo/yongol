//ff:func feature=cli type=util control=sequence
//ff:what Explain — 진단 코드의 설명과 예시를 출력한다
package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func Explain(ctx tangine.Context, b tangine.Backing) error {
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	if len(paths) != 1 {
		return usageErr(CodeArguments, "yongl explain: want one CODE, e.g. yongl explain FTP-002")
	}
	s, info := findCode(strings.ToUpper(paths[0]))
	if s == nil {
		return usageErr(CodeUnknownCode, fmt.Sprintf("yongl explain: unknown code %q (yongl <SSOT> codes lists them)", paths[0]))
	}
	printExplain(os.Stdout, s, info)
	return nil
}
