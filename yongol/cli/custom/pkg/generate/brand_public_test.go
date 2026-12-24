//ff:func feature=generate type=test control=sequence
//ff:what brandPublic 시험 — 래스터 로고: images에 있는 것은 복사, 없는 것은 파생(크기·배경·위치), 매니페스트, 결정적. SVG 로고는 복사(+favicon.svg), 세트가 빠지면 오류. 로고 없음·디코딩 실패도 오류
package generate

import (
	"bytes"
	"image"
	"image/color"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestBrandPublic(t *testing.T) {
	icon192 := logoPNG(192, 192)
	specs := writeTree(t, map[string]string{"brand/Logo.PNG": logoPNG(400, 200), "brand/images/icon-192.png": icon192})
	md := manifest.Metadata{Name: "shop", Logo: "brand/Logo.PNG", Images: "brand/images"}
	files, err := brandPublic(specs, md)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"public/apple-touch-icon.png", "public/favicon.ico", "public/icon-192.png", "public/icon-512.png", "public/icon-maskable-512.png", "public/logo.png", "public/og-image.png", "public/site.webmanifest"}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Fatalf("files %v, want %v", got, want)
	}
	if string(files["public/icon-192.png"]) != icon192 || string(files["public/logo.png"]) != logoPNG(400, 200) {
		t.Error("icon-192.png or logo.png not copied as is")
	}
	red, white, clear := color.NRGBA{R: 255, A: 255}, color.NRGBA{255, 255, 255, 255}, color.NRGBA{}
	expectPixels(t, "icon-512", decodePNG(t, "icon-512", files["public/icon-512.png"]), image.Pt(512, 512), map[image.Point]color.NRGBA{{0, 0}: clear, {256, 256}: red, {256, 100}: clear})
	expectPixels(t, "apple", decodePNG(t, "apple", files["public/apple-touch-icon.png"]), image.Pt(180, 180), map[image.Point]color.NRGBA{{0, 0}: white, {90, 90}: red})
	// 400×200 inside the 409.6 px safe circle: 366×183 at (73, 164).
	expectPixels(t, "maskable", decodePNG(t, "maskable", files["public/icon-maskable-512.png"]), image.Pt(512, 512), map[image.Point]color.NRGBA{{0, 0}: white, {60, 256}: white, {256, 150}: white, {256, 256}: red, {80, 256}: red})
	// fitted in 720×378: 720×360 at (240, 135).
	expectPixels(t, "og", decodePNG(t, "og", files["public/og-image.png"]), image.Pt(1200, 630), map[image.Point]color.NRGBA{{0, 0}: white, {230, 315}: white, {600, 120}: white, {250, 315}: red, {600, 315}: red})
	ico := files["public/favicon.ico"]
	if len(ico) < 6+16*3 || !bytes.Equal(ico[:6], []byte{0, 0, 1, 0, 3, 0}) || ico[6] != 16 || ico[22] != 32 || ico[38] != 48 {
		t.Errorf("favicon.ico header % x", ico[:min(len(ico), 54)])
	}
	if !strings.Contains(string(files["public/site.webmanifest"]), `"name": "shop"`) {
		t.Errorf("site.webmanifest:\n%s", files["public/site.webmanifest"])
	}
	again, _ := brandPublic(specs, md)
	if !maps.EqualFunc(files, again, bytes.Equal) {
		t.Error("not deterministic")
	}
	svg := writeTree(t, map[string]string{"logo.svg": "<svg/>", "img/favicon.ico": "i", "img/apple-touch-icon.png": "a", "img/icon-192.png": "1", "img/icon-512.png": "5", "img/icon-maskable-512.png": "m", "img/og-image.png": "o"})
	if files, err = brandPublic(svg, manifest.Metadata{Logo: "logo.svg", Images: "img"}); err != nil || string(files["public/favicon.svg"]) != "<svg/>" || string(files["public/logo.svg"]) != "<svg/>" || string(files["public/og-image.png"]) != "o" {
		t.Errorf("svg logo: %v %v", slices.Sorted(maps.Keys(files)), err)
	}
	for _, md := range []manifest.Metadata{{Logo: "logo.svg"}, {}, {Logo: "img/favicon.ico"}, {Logo: "none.png"}} {
		if _, err := brandPublic(svg, md); err == nil {
			t.Errorf("%+v: want an error", md)
		}
	}
}
