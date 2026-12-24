//ff:func feature=cli type=util control=iteration dimension=1
//ff:what exportManual — 단일 앱 매뉴얼을 요청한 경로로 내보낸다
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func exportManual(arts, out string) error {
	files, err := os.ReadDir(arts)
	if err != nil {
		return err
	}
	var manuals []string
	for _, f := range files {
		if f.Type().IsRegular() && strings.HasSuffix(f.Name(), "-manual.md") {
			manuals = append(manuals, f.Name())
		}
	}
	if len(manuals) != 1 {
		return fmt.Errorf("--out requires exactly one generated diagnostic manual, found %d", len(manuals))
	}
	data, err := os.ReadFile(filepath.Join(arts, manuals[0]))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	return os.WriteFile(out, data, 0644)
}
