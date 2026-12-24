//ff:type feature=manifest type=model
//ff:what brandFile — specs에서 읽은 브랜드 이미지 파일 하나(담은 크기들, 못 읽은 까닭)
package manifest

import "image"

// brandFile is one brand image read from the specs folder: the pixel
// sizes it holds (one for a PNG or WebP, one per entry for an ICO, none
// for an SVG, which is not decoded) or, when it cannot be read or
// decoded, why (Problem).
type brandFile struct {
	Sizes   []image.Point
	Problem string
}
