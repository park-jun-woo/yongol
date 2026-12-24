//ff:func feature=features type=test control=sequence
//ff:what ParseLock — 레거시 .yongol(hashes만)을 읽고, 빈 파일은 빈 잠금, 모르는 키·문법 오류는 FTP-003·FTP-002
package features

import "testing"

func TestParseLock(t *testing.T) {
	l, diags := ParseLock(".yongol", []byte("hashes:\n  features.yaml: sha256:f920\n"))
	expectDiags(t, diags)
	if l.Hashes[FileName] != "sha256:f920" || l.Features != nil {
		t.Errorf("legacy lock: %+v", l)
	}
	l, diags = ParseLock(".yongol", nil)
	expectDiags(t, diags)
	if l == nil || l.Hashes != nil || l.Features != nil {
		t.Errorf("empty file: %+v", l)
	}
	_, diags = ParseLock(".yongol", []byte("hashes: {}\napproved_by: me\n"))
	expectDiags(t, diags, "FTP-003 2:1")
	expectMessage(t, diags, 0, `unknown key "approved_by" in the document; known keys: features, hashes`)
	if diags[0].File != ".yongol" {
		t.Errorf("file: %q", diags[0].File)
	}
	_, diags = ParseLock(".yongol", []byte("hashes: [\n"))
	expectDiags(t, diags, "FTP-002 1:0")
}
