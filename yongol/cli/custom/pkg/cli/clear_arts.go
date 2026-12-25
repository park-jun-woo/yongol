//ff:func feature=cli type=util control=sequence
//ff:what clearArts — yongl gen 전에 기존 ARTS 폴더를 지운다. 없으면 그대로, 폴더가 아니거나 SPECS와 겹치거나 산출물로 확인되지 않는 폴더면 지우지 않고 오류
package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// clearArts only clears a dedicated output tree disjoint from specs.
func clearArts(specs, arts string) error {
	if err := checkArtsLocation(specs, arts); err != nil {
		return err
	}
	entries, err := os.ReadDir(arts)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && name == "backend" {
			mod, err := os.Lstat(filepath.Join(arts, name, "go.mod"))
			if err != nil || !mod.Mode().IsRegular() {
				return fmt.Errorf("ARTS %s contains an unrecognized backend; choose a fresh output directory", arts)
			}
			continue
		}
		if entry.IsDir() && (name == "frontend" || name == "tests") {
			if err := checkArtsChildren(filepath.Join(arts, name), name); err != nil {
				return err
			}
			continue
		}
		if entry.Type().IsRegular() && strings.HasSuffix(name, "-manual.md") {
			continue
		}
		if entry.Type().IsRegular() && name == "authz.json" && generatedAuthz(filepath.Join(arts, name)) {
			continue
		}
		return fmt.Errorf("ARTS %s contains unrecognized content; use a dedicated output directory", arts)
	}
	return os.RemoveAll(arts)
}
