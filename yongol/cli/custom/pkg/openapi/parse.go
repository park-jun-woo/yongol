//ff:func feature=openapi type=parser control=sequence
//ff:what Parse — openapi 버전을 먼저 판별하고(지원하지 않으면 OAP-005), kin-openapi로 적재해 그 버전의 규칙 세트로 검사한 위치(바이트 열) 있는 진단을 돌려준다
package openapi

import (
	"net/url"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Parse reads the `openapi:` version the source declares and selects its
// rule set (ruleSets) before kin-openapi sees the file: a version without
// a set is one OAP-005 diagnostic and the file is neither loaded nor
// checked. A supported file is loaded with kin-openapi (origins recorded,
// local external $refs resolved relative to path) and checked by the
// rules of its version. When the source is not YAML (a JSON file YAML
// rejects, such as one with a key given twice) the version is taken from
// the loaded model instead. Every problem becomes a file:line:col
// diagnostic; nothing is dropped. Columns are bytes: yaml and kin-openapi
// count characters, so each column is converted with the bytes of its own
// file (data for path, the loaded bytes for an external $ref file). When
// the version is not supported or the load fails Document.T is nil; when
// only a rule fails T holds the loaded model, but callers must not check
// or generate from it.
func Parse(path string, data []byte) (*Document, []diagnostic.Diagnostic) {
	doc := &Document{File: path}
	root := &url.URL{Path: filepath.ToSlash(path)}
	srcs := map[string][]byte{path: data, originFile(root.String()): data}
	if v, at, ok := declaredVersion(path, data); ok {
		if _, ds := selectRules(v, at); ds != nil {
			return doc, byteCols(srcs, ds)
		}
	}
	t, err := newLoader(srcs).LoadFromDataWithPath(data, root)
	if err != nil {
		return doc, orderDiagnostics(byteCols(srcs, loadDiagnostics(path, data, err)))
	}
	rules, ds := selectRules(t.OpenAPI, diagnostic.Pos{File: path})
	if ds != nil {
		return doc, ds
	}
	doc.T = t
	return doc, orderDiagnostics(byteCols(srcs, runRules(rules, path, t)))
}
