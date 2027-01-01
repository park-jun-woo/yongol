//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what listFiles — 하위 디렉터리까지 이름 순으로 파일을 모으고, 없는 디렉터리는 오류 하나, 못 읽는 하위 디렉터리마다 오류를 모으고 나머지는 계속
package tangdown

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestListFiles(t *testing.T) {
	dir := t.TempDir()
	if files, errs := listFiles(filepath.Join(dir, "none")); files != nil || len(errs) != 1 || !errors.Is(errs[0], fs.ErrNotExist) {
		t.Errorf("missing dir = %v, %v", files, errs)
	}
	infraWrite(t, filepath.Join(dir, "b.md"), "")
	infraWrite(t, filepath.Join(dir, "a", "x", "y.md"), "")
	infraWrite(t, filepath.Join(dir, "a", "z.md"), "")
	want := []string{filepath.Join(dir, "a", "x", "y.md"), filepath.Join(dir, "a", "z.md"), filepath.Join(dir, "b.md")}
	if files, errs := listFiles(dir); errs != nil || !reflect.DeepEqual(files, want) {
		t.Errorf("tree = %v, %v; want %v", files, errs, want)
	}
	locked := []string{filepath.Join(dir, "a", "y"), filepath.Join(dir, "a0")}
	for _, l := range locked {
		if err := os.Mkdir(l, 0o000); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(l, 0o755)
	}
	files, errs := listFiles(dir)
	if runtime.GOOS == "windows" {
		// os.Mkdir's mode bits do not set a Windows deny ACL.
		if len(errs) != 0 || !reflect.DeepEqual(files, want) {
			t.Errorf("readable subdirs = %v, %v", files, errs)
		}
		return
	}
	if len(errs) != 2 || !errors.Is(errs[0], fs.ErrPermission) || errPath(errs[0], "") != locked[0] || errPath(errs[1], "") != locked[1] || !reflect.DeepEqual(files, want) {
		t.Errorf("locked subdirs = %v, %v; want %v and permission errors at %v", files, errs, want, locked)
	}
}
