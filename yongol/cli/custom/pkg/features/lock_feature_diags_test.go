//ff:func feature=features type=test control=sequence
//ff:what lockFeatureDiags — 잠금에 없는 feature는 FTV-021, 해시가 다른 feature는 FTV-020, 같은 것은 진단 없음(원문 순서)
package features

import "testing"

func TestLockFeatureDiags(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	cur := Hash(doc)
	lock := &Lock{Features: map[string]string{"account": "sha256:old"}}
	diags := lockFeatureDiags(doc, cur, lock)
	expectDiags(t, diags, "FTV-021 14:5", "FTV-020 27:5")
	expectMessage(t, diags, 1, `feature "account" changed`)
	lock.Features["post"], lock.Features["account"] = cur.Features["post"], cur.Features["account"]
	expectDiags(t, lockFeatureDiags(doc, cur, lock))
}
