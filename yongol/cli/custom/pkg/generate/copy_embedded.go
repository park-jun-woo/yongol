//ff:func feature=generate type=util control=iteration dimension=2
//ff:what copyEmbedded — 소스의 go:embed 패턴과 일치하는 공개 리소스만 패키지 상대 경로로 옮긴다
package generate

import (
	"fmt"
	"go/build"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func copyEmbedded(src, dst string) error {
	pkg, err := build.ImportDir(src, build.ImportComment)
	if err != nil {
		return err
	}
	patterns := append(pkg.EmbedPatterns, pkg.TestEmbedPatterns...)
	patterns = append(patterns, pkg.XTestEmbedPatterns...)
	if len(patterns) == 0 {
		return nil
	}
	for _, p := range patterns {
		if !fs.ValidPath(p) || p == "." || path.Ext(p) == "" || strings.ContainsAny(p, ":\\") {
			return fmt.Errorf("unsafe go:embed pattern %q", p)
		}
		if _, err := path.Match(p, ""); err != nil {
			return err
		}
	}
	matched := map[string]bool{}
	err = filepath.WalkDir(src, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if file == src {
			return nil
		}
		n := strings.ToLower(d.Name())
		if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || n == "testdata" || n == "vendor" || strings.Contains(n, ".env") || strings.Contains(n, ".key") || strings.Contains(n, ".pem") || strings.Contains(n, "secret") || strings.Contains(n, "credential") || strings.Contains(n, "password") || strings.Contains(n, "private") || strings.Contains(n, "token") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if _, err := os.Lstat(filepath.Join(file, "go.mod")); err == nil {
				return filepath.SkipDir
			} else if !os.IsNotExist(err) {
				return err
			}
		}
		if !d.Type().IsRegular() {
			return nil
		}
		switch filepath.Ext(n) {
		case ".sql", ".py", ".html", ".css", ".js", ".tmpl", ".txt", ".md", ".svg", ".png", ".jpg", ".jpeg", ".webp", ".json", ".csv", ".tsv", ".yaml", ".yml", ".xml", ".toml", ".wasm", ".bin":
		default:
			return nil
		}
		rel, err := filepath.Rel(src, file)
		if err != nil {
			return err
		}
		found := false
		for _, p := range patterns {
			if ok, _ := path.Match(p, filepath.ToSlash(rel)); ok {
				matched[p] = true
				found = true
			}
		}
		if !found {
			return nil
		}
		return copyFile(file, filepath.Join(dst, rel))
	})
	if err != nil {
		return err
	}
	for _, p := range patterns {
		if !matched[p] {
			return fmt.Errorf("no eligible resource for go:embed %q in %s", p, src)
		}
	}
	return nil
}
