//ff:func feature=generate type=generator control=sequence
//ff:what webManifest — site.webmanifest 내용: name은 title(없으면 name), icons는 192·512·maskable 512
package generate

import (
	"encoding/json"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// webManifest is the content of public/site.webmanifest: name is
// metadata.title (metadata.name when there is no title), icons are
// icon-192.png, icon-512.png and icon-maskable-512.png (purpose maskable).
// Indented JSON with a final newline; the same metadata gives the same
// bytes.
func webManifest(md manifest.Metadata) []byte {
	doc := webManifestDoc{Name: siteTitle(md), Icons: []webManifestIcon{
		{Src: "/icon-192.png", Sizes: "192x192", Type: "image/png"},
		{Src: "/icon-512.png", Sizes: "512x512", Type: "image/png"},
		{Src: "/icon-maskable-512.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
	}}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		panic(err) // a struct of strings always marshals
	}
	return append(out, '\n')
}
