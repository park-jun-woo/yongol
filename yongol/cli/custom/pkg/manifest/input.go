//ff:type feature=manifest type=model
//ff:what input — 탐지 함수가 읽는 입력(결정 Manifest, 기본값을 채운 Effective, specs 폴더와 그 안에서 한 번 읽은 브랜드 이미지)
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// input is what detectors read: the declared decisions and their resolved
// effective values, and for the brand image rules the specs folder (dir,
// Options.Dir; "" reads nothing) with the brand files read from it once
// (readBrand fills brand). Detectors never read positions; findings carry
// key paths.
type input struct {
	controllerWritten bool
	keys              map[string]diagnostic.Pos // every written key path (Source.Positions); nil without a source
	m                 *Manifest
	e                 *Effective
	dir               string
	brand             *brandFiles
}
