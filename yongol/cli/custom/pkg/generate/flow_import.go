//ff:func feature=generate type=util control=sequence
//ff:what flowImport — app의 services 아래 TANGDOWN 패키지 디렉터리(슬래시 경로, 루트 ".")의 생성 Go 패키지 import 경로
package generate

import "path"

// flowImport is the import path of the Go package generated from the TANGDOWN
// package at <app>/services/<dir> of the app whose Go package name is app
// (appPkg): internal/tangdown/<app>/services/<dir>, the services tree
// mirrored under one folder per app so that the directory name is the
// package name.
func flowImport(module, app, dir string) string {
	return module + "/" + path.Join("internal/tangdown", app, "services", dir)
}
