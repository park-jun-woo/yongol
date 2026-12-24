//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what deriveICO — 크기마다 로고를 투명 정사각에 맞춰 그려 PNG 항목 ICO로 묶는다
package generate

import "image"

// deriveICO draws the logo fitted on a transparent square of each size
// and packs the PNGs into one ICO (encodeICO), in the order of sizes.
func deriveICO(sizes []image.Point, logo image.Image) ([]byte, error) {
	var entries [][]byte
	for _, s := range sizes {
		p, err := encodePNG(placeLogo(s, nil, logo, fitScale(logo.Bounds(), s)))
		if err != nil {
			return nil, err
		}
		entries = append(entries, p)
	}
	return encodeICO(sizes, entries), nil
}
