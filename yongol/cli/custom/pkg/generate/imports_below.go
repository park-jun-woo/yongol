//ff:func feature=generate type=util control=sequence
//ff:what importsBelow — 폴더 아래 Go 파일들의 import 경로를 모은다(testdata와 읽히지 않는 파일은 뺀다)
package generate

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// importsBelow returns the import paths of the Go files below dir. A file
// that does not parse is left to the go command, which names it.
func importsBelow(dir string) (map[string]bool, error) {
	out := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return nil
		}
		for _, spec := range f.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			out[p] = true
		}
		return nil
	})
	return out, err
}
