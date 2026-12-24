//ff:func feature=features type=test control=sequence
//ff:what lockRemovedDiags — 잠금에만 있는 feature마다 features 키 위치에 FTV-022(id 순), 지금도 있는 것은 진단 없음
package features

import "testing"

func TestLockRemovedDiags(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	lock := &Lock{Features: map[string]string{"zeta": "sha256:z", "post": "sha256:p", "alpha": "sha256:a"}}
	diags := lockRemovedDiags(doc, Hash(doc), lock)
	expectDiags(t, diags, "FTV-022 13:1", "FTV-022 13:1")
	expectMessage(t, diags, 0, `approved feature "alpha" was removed`)
	expectMessage(t, diags, 1, `approved feature "zeta" was removed`)
	expectDiags(t, lockRemovedDiags(doc, Hash(doc), &Lock{}))
}
