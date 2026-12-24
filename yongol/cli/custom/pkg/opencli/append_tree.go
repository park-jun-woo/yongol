//ff:func feature=opencli type=parser control=iteration dimension=1
//ff:what Document.appendTree — 공식 codec의 명령 트리를 경로순으로 편다
package opencli

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/bcdxn/opencli/spec"
)

func (doc *Document) appendTree(node *spec.CommandItem, raws map[string]any) error {
	cmd := Command{CommandItem: *node}
	root, _, _ := strings.Cut(cmd.CommandLine, " ")
	if root == "" || root != doc.Info.Binary {
		return fmt.Errorf("command %q must start with binary %q", cmd.CommandLine, doc.Info.Binary)
	}
	if !cmd.Derived {
		rawRoot, _, _ := strings.Cut(strings.ReplaceAll(cmd.CommandLineRaw, "\t", " "), " ")
		if rawRoot != doc.Info.Binary {
			return fmt.Errorf("command %q must start with binary %q", cmd.CommandLineRaw, doc.Info.Binary)
		}
		item, _ := raws[cmd.CommandLineRaw].(map[string]any)
		if err := cmd.bind(item); err != nil {
			return err
		}
		delete(raws, cmd.CommandLineRaw)
	}
	doc.Commands = append(doc.Commands, cmd)
	children := slices.SortedFunc(slices.Values(node.Commands), func(a, b *spec.CommandItem) int { return cmp.Compare(a.Segment, b.Segment) })
	for _, child := range children {
		if err := doc.appendTree(child, raws); err != nil {
			return err
		}
	}
	return nil
}
