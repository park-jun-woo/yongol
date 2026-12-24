//ff:func feature=cli type=util control=sequence
//ff:what Generate — 검사를 거친 명세로 산출물을 생성하고 백엔드 의존성을 정리한다
package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/generate"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Generate(ctx tangine.Context, b tangine.Backing) error {
	paths, err := paths(ctx, b)
	if err != nil {
		return err
	}
	fs, err := tangine.Arg[*yongol.Fullstack](ctx, b, "project")
	if err != nil {
		return err
	}
	if fs == nil || len(paths) != 2 || paths[0] != fs.SpecsDir {
		return usageErr(CodeArguments, "yongl gen: project path must match the checked source")
	}
	if fs.Manifest != nil && fs.Manifest.Manifest != nil && fs.Manifest.Manifest.Extends != "" {
		if err := checkArtsLocation(filepath.Join(fs.SpecsDir, fs.Manifest.Manifest.Extends), paths[1]); err != nil {
			return fmt.Errorf("yongl gen: %w", err)
		}
	}
	if err := clearArts(fs.SpecsDir, paths[1]); err != nil {
		return fmt.Errorf("yongl gen: %w", err)
	}
	if err := generate.Generate(fs, paths[1]); err != nil {
		return fmt.Errorf("yongl gen: %w", err)
	}
	backend := filepath.Join(paths[1], "backend")
	if _, err := os.Stat(filepath.Join(backend, "go.mod")); err == nil {
		if err := tidyBackend(backend, os.Stderr); err != nil {
			return fmt.Errorf("yongl gen: %w", err)
		}
	}
	return nil
}
