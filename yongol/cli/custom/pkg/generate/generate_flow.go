//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateFlow — TANGDOWN 문서 하나를 tangdown Go API로 생성해 internal/tangdown/<문서>/<이름>.go에 쓴다
package generate

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/gen"
)

// generateFlow generates the document at services/<rel> (slash path) with
// tangdown gen into its own package internal/tangdown/<rel without .md>. tangdown
// derives sibling-document imports from the document's place under the
// nearest go.mod, so the AST is generated as if it sat at that place in the
// backend (go.mod must exist), then the See imports are rewritten
// (seeImportPath). It returns the generated source.
func generateFlow(d *tangdown.Document, rel, backend, module string) (string, error) {
	if d.AST == nil {
		return "", fmt.Errorf("services/%s: not parsed", rel)
	}
	doc := strings.TrimSuffix(rel, path.Ext(rel))
	dir := filepath.Join(backend, "internal", "tangdown", filepath.FromSlash(doc))
	ast := *d.AST
	ast.Path = filepath.Join(dir, path.Base(rel))
	src, err := gen.GenerateWithOptions(&ast, gen.GenerateOptions{})
	if err != nil {
		return "", fmt.Errorf("services/%s: %w", rel, err)
	}
	paths := map[string]string{}
	for _, s := range ast.Sees {
		if p, ok := seeImportPath(s.Package, path.Dir(rel), module); ok {
			paths[goImportName(s.Alias)] = p
		}
	}
	src = rewriteImports(src, paths)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return src, os.WriteFile(filepath.Join(dir, path.Base(doc)+".go"), []byte(src), 0o644)
}
