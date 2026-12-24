//ff:func feature=generate type=test control=sequence
//ff:what localModuleDir 시험 — 엔진 자신의 함수는 엔진 모듈 폴더, 모듈 캐시의 릴리즈로 빌드한 의존성은 ""
package generate

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/gen"
)

func TestLocalModuleDir(t *testing.T) {
	pc := reflect.ValueOf(gen.GenerateWithOptions).Pointer()
	file, _ := runtime.FuncForPC(pc).FileLine(pc)
	if dir := localModuleDir(gen.GenerateWithOptions); (dir == "") != strings.Contains(file, "@") {
		t.Errorf("tangcore: %q from %s", dir, file)
	}
	if _, err := os.Stat(filepath.Join(localModuleDir(func() {}), "pkg", "generate")); err != nil {
		t.Errorf("yongol itself: %v", err)
	}
}
