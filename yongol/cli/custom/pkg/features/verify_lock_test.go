//ff:func feature=features type=test control=sequence
//ff:what VerifyLock — nil 잠금은 모두 미승인, 승인 그대로·꼴만 바뀜은 0, 바뀐 feature만 FTV-020, 지운 feature는 FTV-022, 안 쓰는 테이블 변경은 FTV-023(feature 진단이 있으면 생략)
package features

import (
	"strings"
	"testing"
)

func TestVerifyLock(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	diags := VerifyLock(doc, nil)
	expectDiags(t, diags, "FTV-021 14:5", "FTV-021 27:5")
	expectMessage(t, diags, 0, `feature "post" is not approved`)
	if diags[0].Advice == "" || diags[0].Phase != "validate" {
		t.Errorf("advice/phase: %+v", diags[0])
	}

	lock := Hash(doc)
	expectDiags(t, VerifyLock(doc, &lock))
	expectDiags(t, VerifyLock(mustParse(t, reformattedFeatures()), &lock))

	changed := mustParse(t, strings.Replace(exampleFeatures(), "가입한다\n", "회원 가입한다\n", 1))
	diags = VerifyLock(changed, &lock)
	expectDiags(t, diags, "FTV-020 27:5")
	expectMessage(t, diags, 0, `feature "account" changed since it was approved`)

	removed := mustParse(t, exampleFeatures()[:strings.Index(exampleFeatures(), "  - id: account")])
	expectDiags(t, VerifyLock(removed, &lock), "FTV-022 13:1")

	tables := mustParse(t, strings.Replace(exampleFeatures(), "features:\n", "  tags: {name: 태그}\nfeatures:\n", 1))
	diags = VerifyLock(tables, &lock)
	expectDiags(t, diags, "FTV-023 1:1")
	expectMessage(t, diags, 0, "tables changed since approval (a table no feature uses)")

	// a feature change hides the whole-file difference it causes
	both := mustParse(t, strings.Replace(strings.Replace(exampleFeatures(), "features:\n", "  tags: {name: 태그}\nfeatures:\n", 1), "가입한다\n", "회원 가입한다\n", 1))
	expectDiags(t, VerifyLock(both, &lock), "FTV-020 28:5")

	// a legacy lock (byte hash, no feature hashes) approves nothing
	legacy := &Lock{Hashes: map[string]string{FileName: "sha256:f920"}}
	expectDiags(t, VerifyLock(doc, legacy), "FTV-021 14:5", "FTV-021 27:5")
}
