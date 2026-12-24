//ff:func feature=generate type=util control=sequence
//ff:what frontendDir — app의 React 앱을 쓰는 폴더 arts/frontend/<app>(app이 하나여도)
package generate

import "path/filepath"

// frontendDir is where the React app of an app is written:
// arts/frontend/<app>, also when there is only one app.
func frontendDir(arts, app string) string {
	return filepath.Join(arts, "frontend", app)
}
