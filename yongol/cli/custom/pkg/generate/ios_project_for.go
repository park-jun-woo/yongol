//ff:func feature=generate type=util control=iteration dimension=1
//ff:what iosProjectFor — iPhone 앱 템플릿의 값을 만든다. Swift 모듈 안에서 이름이 겹치는 소스와 제어 문자가 든 경로는 오류
package generate

import (
	"fmt"
	"path"
	"strings"
	"unicode"
)

// iosProjectFor returns the values of the templates. The files of a Swift
// module need different names whatever their folders, so a custom source
// named as another source is an error.
func iosProjectFor(data mobileData) (iosProject, error) {
	p := iosProject{mobileData: data, Sources: []string{
		"GatewayApp.swift", "GatewayClient.swift", "GatewayContract.swift", "GatewayKeychain.swift", "GatewayLogin.swift",
		"GatewayOrigin.swift", "GatewaySocket.swift", "GatewayView.swift", "GatewayWebView.swift",
	}}
	seen := map[string]string{}
	for _, name := range p.Sources {
		seen[strings.ToLower(name)] = "App/" + name
	}
	for _, file := range data.Custom {
		if strings.ContainsFunc(file, unicode.IsControl) {
			return iosProject{}, fmt.Errorf("custom/ios: control character in the path %q", file)
		}
		name := strings.ToLower(path.Base(file))
		if other, ok := seen[name]; ok {
			return iosProject{}, fmt.Errorf("custom/ios/%s: same file name as %s; the files of a Swift module need different names", file, other)
		}
		seen[name] = "custom/ios/" + file
	}
	return p, nil
}
