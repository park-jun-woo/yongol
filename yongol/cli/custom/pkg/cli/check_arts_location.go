//ff:func feature=cli type=util control=iteration dimension=1
//ff:what checkArtsLocation — 미생성 경로도 가장 가까운 기존 조상에서 링크를 풀어 명세와 겹치는지 검사
package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

func checkArtsLocation(specs, arts string) error {
	s, err := realPath(specs)
	if err != nil {
		return err
	}
	if arts == "" {
		return fmt.Errorf("empty ARTS path")
	}
	probe := arts
	for {
		_, err := os.Lstat(probe)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			return err
		}
		probe = parent
	}
	a, err := realPath(probe)
	if err != nil {
		return err
	}
	if probe == arts {
		if rel, err := filepath.Rel(a, s); err == nil && filepath.IsLocal(rel) {
			return fmt.Errorf("ARTS %s is the specs directory %s or contains it; not removing it", arts, specs)
		}
		st, err := os.Lstat(arts)
		if err != nil {
			return err
		}
		if !st.IsDir() {
			return fmt.Errorf("ARTS %s is not a directory; not removing it", arts)
		}
	}
	if rel, err := filepath.Rel(s, a); err == nil && filepath.IsLocal(rel) {
		return fmt.Errorf("ARTS %s is inside the specs directory %s", arts, specs)
	}
	return nil
}
