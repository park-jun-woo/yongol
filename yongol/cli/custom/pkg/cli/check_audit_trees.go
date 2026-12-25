//ff:func feature=cli type=util control=sequence
//ff:what checkAuditTrees — 감사할 ROOT가 SPECS 자신이거나 그 상위·내부(링크 경유 포함)이면 거부
package cli

import "fmt"

func checkAuditTrees(specs, root string) error {
	inside, err := insideDir(root, specs)
	if err != nil {
		return err
	}
	around, err := insideDir(specs, root)
	if err != nil {
		return err
	}
	if inside || around {
		return fmt.Errorf("audit ROOT %s overlaps the specs directory %s", root, specs)
	}
	return nil
}
