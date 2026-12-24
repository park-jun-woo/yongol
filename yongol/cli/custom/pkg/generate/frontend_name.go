//ff:func feature=generate type=util control=sequence
//ff:what frontendName — React 앱의 npm 패키지 이름: frontend.name, 비었으면 metadata.name
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// frontendName is the npm package name of the generated React app:
// frontend.name, or metadata.name (the project's machine name) when that
// is empty.
func frontendName(m *manifest.Manifest) string {
	if m.Frontend != nil && m.Frontend.Name != "" {
		return m.Frontend.Name
	}
	return m.Metadata.Name
}
