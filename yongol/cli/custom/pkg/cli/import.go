//ff:func feature=cli type=util control=iteration dimension=1
//ff:what Import — OpenAPI 문서에서 TANGDOWN 호스트를 생성한다
package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/external"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Import(ctx tangine.Context, b tangine.Backing) error {
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	if len(paths) != 2 {
		return usageErr(CodeArguments, fmt.Sprintf("yongl import: want two PATHs (the OpenAPI document, file or URL, and the package folder to write), got %d", len(paths)))
	}
	rep, err := external.Generate(paths[0], paths[1])
	for _, s := range rep.Skipped {
		fmt.Fprintf(os.Stderr, "yongl import: skipped %s\n", s)
	}
	if err != nil {
		return fmt.Errorf("yongl import: %w", err)
	}
	for _, s := range rep.Stale {
		fmt.Fprintf(os.Stderr, "yongl import: stale %s: an earlier import wrote it and this one did not; remove it\n", s)
	}
	fmt.Fprintf(os.Stdout, "%s: package %s, %d functions: %s\n", paths[1], rep.Package, len(rep.Funcs), strings.Join(rep.Funcs, ", "))
	return nil
}
