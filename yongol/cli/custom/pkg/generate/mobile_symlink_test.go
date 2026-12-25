//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileSymlink — 고른 플랫폼의 custom 소스 파일, 하위 폴더, 플랫폼 폴더 자체가 심볼릭 링크인 경우마다 생성을 거부하는지 확인한다
package generate

import "testing"

func TestMobileSymlink(t *testing.T) {
	for _, tc := range []struct{ name, platform, link, target string }{
		{"android file", "android", "android/Out.kt", "Out.kt"},
		{"android folder", "android", "android/more", "."},
		{"android root", "android", "android", "."},
		{"ios file", "ios", "ios/Out.swift", "Out.swift"},
		{"ios folder", "ios", "ios/more", "."},
		{"ios root", "ios", "ios", "."},
	} {
		t.Run(tc.name, func(t *testing.T) { refuseMobileLink(t, tc.platform, tc.link, tc.target) })
	}
}
