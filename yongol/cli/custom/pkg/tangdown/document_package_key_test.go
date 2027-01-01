//ff:func feature=tangdown type=test control=sequence
//ff:what Document.packageKey — 자원 문서는 "..", 흐름 문서는 그 폴더
package tangdown

import (
	"path/filepath"
	"testing"
)

func TestDocumentPackageKey(t *testing.T) {
	r := &Document{Path: "services/posts.md", Kind: KindResource}
	f := &Document{Path: "services/post/Create.md", Kind: KindFlow}
	if r.packageKey() != "services" || f.packageKey() != filepath.FromSlash("services/post") {
		t.Errorf("packageKey = %q, %q", r.packageKey(), f.packageKey())
	}
}
