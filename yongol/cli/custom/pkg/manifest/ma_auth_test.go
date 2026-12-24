//ff:func feature=manifest type=test control=sequence
//ff:what maAuth — backend.auth가 없으면 nil, 있으면 그 블록
package manifest

import (
	"testing"
)

func TestMaAuth(t *testing.T) {
	if maAuth(&input{m: &Manifest{}}) != nil {
		t.Error("absent auth: want nil")
	}
	a := &Auth{}
	if maAuth(&input{m: &Manifest{Backend: Backend{Auth: a}}}) != a {
		t.Error("declared auth: want the block")
	}
}
