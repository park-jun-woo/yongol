//ff:func feature=manifest type=util control=sequence
//ff:what readBrandImage — images 폴더의 세트 파일 하나를 읽는다: .ico는 항목 크기들, .png는 PNG로 디코딩한 크기
package manifest

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// readBrandImage reads one file of the image set at path: favicon.ico
// must be an ICO (its entry sizes, icoSizes), every other name a PNG.
func readBrandImage(path string) brandFile {
	data, err := os.ReadFile(path)
	if err != nil {
		return brandFile{Problem: "cannot be read: " + err.Error()}
	}
	if filepath.Ext(path) == ".ico" {
		sizes, err := icoSizes(data)
		if err != nil {
			return brandFile{Problem: "is not an ICO file: " + err.Error()}
		}
		return brandFile{Sizes: sizes}
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return brandFile{Problem: "is not a PNG image: " + err.Error()}
	}
	return brandFile{Sizes: []image.Point{{cfg.Width, cfg.Height}}}
}
