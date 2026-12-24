//ff:func feature=features type=parser control=sequence
//ff:what ParseLock — .yongol 바이트를 엄격하게 읽어 Lock과 parse 진단을 돌려준다
package features

import (
	"reflect"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseLock reads .yongol bytes as strictly as Parse reads features.yaml.
// An empty file is an empty lock: nothing approved.
func ParseLock(path string, data []byte) (*Lock, []diagnostic.Diagnostic) {
	lock := &Lock{}
	root, diags := readDocuments(path, data)
	if root == nil {
		return lock, diags
	}
	d := &decoder{src: &Source{File: path, Positions: map[string]diagnostic.Pos{}}, data: data, diags: diags}
	d.value(root, "", reflect.ValueOf(lock).Elem())
	return lock, d.diags
}
