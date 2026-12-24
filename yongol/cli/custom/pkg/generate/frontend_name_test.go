//ff:func feature=generate type=test control=sequence
//ff:what frontendName 시험 — frontend.name이 있으면 그것, 없으면 metadata.name
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestFrontendName(t *testing.T) {
	m := &manifest.Manifest{Metadata: manifest.Metadata{Name: "blog"}}
	if got := frontendName(m); got != "blog" {
		t.Errorf("no frontend: %q", got)
	}
	m.Frontend = &manifest.Frontend{Name: "blog-web"}
	if got := frontendName(m); got != "blog-web" {
		t.Errorf("frontend.name: %q", got)
	}
}
