//ff:type feature=manifest type=model
//ff:what BrandImage — 브랜드 이미지 세트의 파일 하나(metadata.images와 생성 public/의 고정 이름, 담는 크기들)
package manifest

import "image"

// BrandImage is one file of the brand image set: its fixed name, the same
// in the metadata.images folder and in the generated public/ folder, and
// the pixel sizes it holds. A PNG holds exactly its one size; favicon.ico
// holds every listed size (an ICO with one entry per size).
type BrandImage struct {
	Name  string
	Sizes []image.Point
}
