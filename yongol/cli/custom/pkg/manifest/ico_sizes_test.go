//ff:func feature=manifest type=test control=sequence
//ff:what icoSizes — 항목 크기를 읽고(0은 256), 머리가 틀리거나 항목이 없거나 자료가 파일 밖이면 오류
package manifest

import (
	"image"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestIcoSizes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.ico")
	writeTestICO(t, path, 16, 256)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := icoSizes(data)
	if want := []image.Point{{16, 16}, {256, 256}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("icoSizes = %v, %v, want %v", got, err, want)
	}
	for _, bad := range [][]byte{nil, []byte("\x00\x00\x02\x00\x01\x00"), []byte("\x00\x00\x01\x00\x00\x00"), data[:len(data)-1]} {
		if _, err := icoSizes(bad); err == nil {
			t.Errorf("icoSizes(%q...) passed", bad[:min(len(bad), 6)])
		}
	}
}
