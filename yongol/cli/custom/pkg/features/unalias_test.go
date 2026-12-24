//ff:func feature=features type=test control=sequence
//ff:what unalias — 별칭 값·키는 풀려 정상 값이 되고(상태 맵 포함), 키 위치·진단은 별칭이 적힌 자리를 쓴다
package features

import "testing"

func TestUnalias(t *testing.T) {
	doc := mustParse(t, ""+
		"tables:\n"+
		"  &k posts:\n"+
		"    name: &n 판매글\n"+
		"    states: &s {a: &x [b], b: []}\n"+
		"  users:\n"+
		"    name: *n\n"+
		"    states: *s\n"+
		"  tags:\n"+
		"    states: {c: *x}\n"+
		"features:\n"+
		"  - ops:\n"+
		"      - data:\n"+
		"          *k : CR\n")
	if doc.Tables["users"].Name != "판매글" || len(doc.Tables["users"].States) != 2 || doc.Tables["users"].States[1].Name != "b" || doc.Tables["tags"].States[0].Next[0] != "b" {
		t.Errorf("aliases not followed: %+v", doc.Tables)
	}
	if doc.Features[0].Ops[0].Data["posts"] != "CR" {
		t.Errorf("aliased map key not followed: %+v", doc.Features[0].Ops[0].Data)
	}
	expectPos(t, doc.Source, "features[0].ops[0].data.posts", 13, 11)

	_, diags := Parse("features.yaml", []byte("&k tables: {}\n*k : {}\n&u extra: 1\n*u : 2\n"))
	expectDiags(t, diags, "FTP-005 2:1", "FTP-003 3:1", "FTP-005 4:1")
	expectMessage(t, diags, 0, `duplicate key "tables" in the document (first at line 1)`)
}
