//ff:func feature=generate type=util control=sequence
//ff:what siteTitle — 사람이 보는 서비스 이름: metadata.title, 없으면 metadata.name
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// siteTitle is the service name people see: metadata.title, or
// metadata.name when there is no title.
func siteTitle(md manifest.Metadata) string {
	if md.Title != "" {
		return md.Title
	}
	return md.Name
}
