//ff:func feature=generate type=test control=sequence
//ff:what webManifest 시험 — name은 title(없으면 name), icons 192·512·maskable, 들여 쓴 JSON
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestWebManifest(t *testing.T) {
	want := `{
  "name": "Acme Shop",
  "icons": [
    {
      "src": "/icon-192.png",
      "sizes": "192x192",
      "type": "image/png"
    },
    {
      "src": "/icon-512.png",
      "sizes": "512x512",
      "type": "image/png"
    },
    {
      "src": "/icon-maskable-512.png",
      "sizes": "512x512",
      "type": "image/png",
      "purpose": "maskable"
    }
  ]
}
`
	if got := string(webManifest(manifest.Metadata{Name: "shop", Title: "Acme Shop"})); got != want {
		t.Errorf("got:\n%s", got)
	}
	if got := string(webManifest(manifest.Metadata{Name: "shop"})); got[:20] != "{\n  \"name\": \"shop\",\n" {
		t.Errorf("no title:\n%s", got)
	}
}
