//ff:func feature=cli type=util control=iteration dimension=1
//ff:what checkAuditLocation — 신뢰본을 둘 기존 폴더가 SPECS·ROOT 자신이거나 그 안(링크 경유 포함)이면 거부. 둘을 품은 상위 폴더는 허용
package cli

import "fmt"

func checkAuditLocation(specs, root, dir string) error {
	for _, tree := range []string{specs, root} {
		inside, err := insideDir(dir, tree)
		if err != nil {
			return err
		}
		if inside {
			return fmt.Errorf("audit directory %s is inside %s", dir, tree)
		}
	}
	return nil
}
