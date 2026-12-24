//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generatePackage — TANGDOWN 패키지(services 디렉터리 하나)의 문서들을 tangdown GeneratePackage로 Go 패키지 하나(문서마다 파일 하나와 공용 보조 파일)로 쓴다
package generate

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	tangast "github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/gen"
)

// tangdownHelpersFile is the file of the shared tangdown* helpers of a package.
const tangdownHelpersFile = "tangdown_helpers.go"

// generatePackage generates the documents of the TANGDOWN package at
// <app>/services/<dir> with gen.GeneratePackage into
// internal/tangdown/<app>/services/<dir> (app: the app's Go package name):
// one <document>.go per document and tangdown_helpers.go. The See aliases get
// their backend import paths through GenerateOptions.Imports (seeImports;
// groups tells which See paths are TANGDOWN packages of the app). It returns
// all the generated sources joined.
func generatePackage(docs []*tangdown.Document, dir, backend, module, app string, groups map[string][]*tangdown.Document) (string, error) {
	out := filepath.Join(backend, "internal", "tangdown", app, "services", filepath.FromSlash(dir))
	asts := make([]*tangast.Document, len(docs))
	opts := make([]gen.GenerateOptions, len(docs))
	for i, d := range docs {
		if d.AST == nil {
			return "", fmt.Errorf("%s: not parsed", d.Path)
		}
		a := *d.AST
		a.Path = filepath.Join(out, filepath.Base(d.Path))
		imports := seeImports(a.Sees, dir, module, app, groups)
		maps.Copy(imports, d.Imports)
		asts[i], opts[i] = &a, gen.GenerateOptions{Imports: imports}
	}
	files, helpers, err := gen.GeneratePackage(asts, opts)
	if err != nil {
		return "", fmt.Errorf("services/%s: %w", dir, err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	for i, src := range files {
		name := strings.TrimSuffix(filepath.Base(docs[i].Path), filepath.Ext(docs[i].Path)) + ".go"
		if err := os.WriteFile(filepath.Join(out, name), []byte(src), 0o644); err != nil {
			return "", err
		}
	}
	return strings.Join(files, "\n") + helpers, os.WriteFile(filepath.Join(out, tangdownHelpersFile), []byte(helpers), 0o644)
}
