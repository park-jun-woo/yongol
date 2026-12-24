//ff:func feature=manifest type=test-helper control=sequence
//ff:what brandFixture — 브랜드 이미지 규칙과 codes.yaml 예가 읽는 specs 폴더를 임시로 만든다(로고 512·256·SVG, 바른 images, 이름 틀린 typo, 크기 틀린 wrong)
package manifest

import (
	"path/filepath"
	"testing"
)

// brandFixture makes a specs folder for the brand image rules and the
// codes.yaml examples: brand/logo.png (512×400), brand/small.png
// (256×200), brand/logo.svg, brand/images (the whole set at the right
// sizes), brand/typo (favicon.png and a sub-folder) and brand/wrong
// (icon-192.png at 100×100, favicon.ico without 48, og-image.png that is
// not a PNG), plus the app folder admin/ (admin/api/openapi.yaml) the app
// rules read.
func brandFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	at := func(p string) string { return filepath.Join(dir, filepath.FromSlash(p)) }
	writeTestPNG(t, at("brand/logo.png"), 512, 400)
	writeTestPNG(t, at("brand/small.png"), 256, 200)
	writeTestFile(t, at("brand/logo.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`))
	writeTestICO(t, at("brand/images/favicon.ico"), 16, 32, 48)
	writeTestPNG(t, at("brand/images/apple-touch-icon.png"), 180, 180)
	writeTestPNG(t, at("brand/images/icon-192.png"), 192, 192)
	writeTestPNG(t, at("brand/images/icon-512.png"), 512, 512)
	writeTestPNG(t, at("brand/images/icon-maskable-512.png"), 512, 512)
	writeTestPNG(t, at("brand/images/og-image.png"), 1200, 630)
	writeTestPNG(t, at("brand/typo/favicon.png"), 32, 32)
	writeTestPNG(t, at("brand/typo/old/icon.png"), 32, 32)
	writeTestPNG(t, at("brand/wrong/icon-192.png"), 100, 100)
	writeTestICO(t, at("brand/wrong/favicon.ico"), 16, 32)
	writeTestFile(t, at("brand/wrong/og-image.png"), []byte("not a png"))
	writeTestFile(t, at("admin/api/openapi.yaml"), []byte("openapi: 3.0.3\n"))
	return dir
}
