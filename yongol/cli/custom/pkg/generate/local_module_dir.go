//ff:func feature=generate type=util control=sequence
//ff:what localModuleDir — yongl에 컴파일된 함수 fn의 소스 경로가 속한 모듈 폴더가 로컬 작업 트리면 그 폴더, 모듈 캐시이거나 못 찾으면 ""
package generate

import (
	"reflect"
	"runtime"
)

// localModuleDir returns the directory of the module that holds fn's source,
// as compiled into this binary, when it is a local checkout: the source path
// is walked up to the nearest go.mod (moduleDirOf). A module in the module
// cache (its directory is named path@version) or a source path that is not
// on disk (a -trimpath build) gives "": no replace is needed there.
func localModuleDir(fn any) string {
	pc := reflect.ValueOf(fn).Pointer()
	file, _ := runtime.FuncForPC(pc).FileLine(pc)
	return localDir(moduleDirOf(file))
}
