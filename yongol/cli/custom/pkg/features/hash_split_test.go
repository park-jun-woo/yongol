//ff:func feature=features type=test control=sequence
//ff:what Hash — 한 파일 카탈로그를 폴더로 쪼개기만 하면(파일 이름·순서·하위 폴더) feature별 해시와 전체 해시가 그대로다
package features

import (
	"maps"
	"testing"
)

func TestHashSplit(t *testing.T) {
	base := Hash(mustParse(t, exampleFeatures()))
	doc, diags := ParsePath(writeFiles(t, splitExample()))
	expectDiags(t, diags)
	expectDiags(t, Check(doc))
	split := Hash(doc)
	if !maps.Equal(split.Features, base.Features) || !maps.Equal(split.Hashes, base.Hashes) {
		t.Errorf("splitting must not change hashes:\n%+v\n%+v", split, base)
	}
	if doc.Features[0].ID != "account" || doc.Features[1].ID != "post" {
		t.Errorf("features in file order: %+v", doc.Features)
	}
	// renaming the files (another order) changes nothing either
	files := splitExample()
	files["z_account.yaml"], files["market/post.yaml"] = files["a_account.yaml"], files["market/post.yaml"]
	delete(files, "a_account.yaml")
	doc, _ = ParsePath(writeFiles(t, files))
	if again := Hash(doc); !maps.Equal(again.Features, base.Features) || !maps.Equal(again.Hashes, base.Hashes) || doc.Features[0].ID != "post" {
		t.Errorf("file names must not change hashes: %+v", again)
	}
	if got := VerifyLock(doc, &base); len(got) != 0 {
		t.Errorf("lock of the single file must verify the folder: %v", got)
	}
}
