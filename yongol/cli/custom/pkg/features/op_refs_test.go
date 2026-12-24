//ff:func feature=features type=test control=sequence
//ff:what opRefs — 모든 feature의 op를 원문 순서대로 키 경로·feature id와 함께 펼치고, feature가 없으면 nil
package features

import "testing"

func TestOpRefs(t *testing.T) {
	refs := opRefs(mustParse(t, exampleFeatures()))
	if len(refs) != 4 {
		t.Fatalf("got %d refs: %+v", len(refs), refs)
	}
	if r := refs[1]; r.Path != "features[0].ops[1]" || r.Feature != "post" || r.Op.OperationID != "ListPosts" {
		t.Errorf("refs[1] = %+v", r)
	}
	if r := refs[3]; r.Path != "features[1].ops[1]" || r.Feature != "account" || r.Op.OperationID != "Health" {
		t.Errorf("refs[3] = %+v", r)
	}
	if refs := opRefs(&Document{}); refs != nil {
		t.Errorf("empty document: %+v", refs)
	}
}
