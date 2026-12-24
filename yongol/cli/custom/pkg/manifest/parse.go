//ff:func feature=manifest type=parser control=sequence
//ff:what Parse — manifest.yaml 바이트를 엄격하게 읽어 Document와 parse 진단을 돌려준다
package manifest

import (
	"reflect"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Parse reads manifest.yaml bytes strictly. Unknown keys, wrongly typed
// values, duplicate keys, merge keys, extra documents and malformed claims
// are reported with file:line:col; nothing is dropped silently. The
// returned Document holds whatever could be read even when diagnostics
// are returned; callers must not check or generate from it in that case.
func Parse(path string, data []byte) (*Document, []diagnostic.Diagnostic) {
	src := &Source{File: path, Positions: map[string]diagnostic.Pos{}}
	doc := &Document{Manifest: &Manifest{}, Source: src}
	root, diags := readDocuments(path, data)
	if root == nil {
		return doc, diags
	}
	d := &decoder{src: src, data: data, diags: diags}
	src.Positions[""] = d.pos(root)
	d.value(root, "", reflect.ValueOf(doc.Manifest).Elem())
	return doc, d.diags
}
