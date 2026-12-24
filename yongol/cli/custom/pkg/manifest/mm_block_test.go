//ff:func feature=manifest type=test control=sequence
//ff:what mmBlock — auth가 없으면 nil, 있으면 그 mfa 블록
package manifest

import (
	"testing"
)

func TestMmBlock(t *testing.T) {
	if mmBlock(&input{m: &Manifest{}}) != nil {
		t.Error("absent auth: want nil")
	}
	m := &MFA{}
	if mmBlock(&input{m: &Manifest{Backend: Backend{Auth: &Auth{MFA: m}}}}) != m {
		t.Error("declared mfa: want the block")
	}
}
