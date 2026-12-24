//ff:func feature=manifest type=util control=sequence
//ff:what logoSVG — 로고가 SVG인가(확장자, 대소문자 무시)
package manifest

import (
	"path"
	"strings"
)

// logoSVG reports whether metadata.logo p names an SVG (extension, case
// ignored): the generator copies it but does not rasterize it.
func logoSVG(p string) bool {
	return strings.ToLower(path.Ext(p)) == ".svg"
}
