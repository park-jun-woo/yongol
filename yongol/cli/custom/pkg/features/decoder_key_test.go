//ff:func feature=features type=test control=sequence
//ff:what decoder.key — 중복 키는 FTP-005(첫 것이 이긴다), 병합 키 "<<"는 FTP-007, null·정수·불·목록 키는 FTP-004, 따옴표 친 키는 받는다
package features

import "testing"

func TestDecoderKey(t *testing.T) {
	// duplicate keys: second occurrence reported, first one wins
	doc, diags := Parse("features.yaml", []byte(""+
		"tables:\n"+
		"  posts:\n"+
		"    name: a\n"+
		"    name: b\n"+
		"  users: {name: u}\n"+
		"  posts: {name: c}\n"+
		"tables: {}\n"))
	expectDiags(t, diags, "FTP-005 4:5", "FTP-005 6:3", "FTP-005 7:1")
	expectMessage(t, diags, 0, `duplicate key "name" in tables.posts (first at line 3)`)
	expectMessage(t, diags, 1, `duplicate key "posts" in tables (first at line 2)`)
	expectMessage(t, diags, 2, `duplicate key "tables" in the document (first at line 1)`)
	if doc.Tables["posts"].Name != "a" || len(doc.Tables) != 2 {
		t.Errorf("the first occurrence must win: %+v", doc.Tables)
	}
	expectPos(t, doc.Source, "tables.posts.name", 3, 5)

	// merge keys: FTP-007 in structs and maps, the merge is not applied
	doc, diags = Parse("features.yaml", []byte(""+
		"tables:\n"+
		"  posts: &p\n"+
		"    name: a\n"+
		"  users:\n"+
		"    <<: *p\n"+
		"features:\n"+
		"  - id: x\n"+
		"    ops:\n"+
		"      - data:\n"+
		"          <<: {posts: C}\n"))
	expectDiags(t, diags, "FTP-007 5:5", "FTP-007 10:11")
	expectMessage(t, diags, 0, `merge key "<<" is not supported in tables.users; write the keys out`)
	expectMessage(t, diags, 1, `in features[0].ops[0].data;`)
	if doc.Tables["users"].Name != "" || len(doc.Features[0].Ops[0].Data) != 0 {
		t.Errorf("merge must not be applied: %+v", doc)
	}

	// key types: only string scalars are accepted
	doc, diags = Parse("features.yaml", []byte(""+
		"tables:\n"+
		"  1: {name: a}\n"+
		"  ~: {name: b}\n"+
		"  true: {name: c}\n"+
		"  ? [a]\n"+
		"  : {name: d}\n"+
		"  \"2\": {name: e}\n"+
		"  posts: {name: f}\n"+
		"7: x\n"))
	expectDiags(t, diags, "FTP-004 2:3", "FTP-004 3:3", "FTP-004 4:3", "FTP-004 5:5", "FTP-004 9:1")
	expectMessage(t, diags, 0, `keys in tables must be strings, got !!int "1"`)
	expectMessage(t, diags, 1, `got !!null "~"`)
	expectMessage(t, diags, 2, `got !!bool "true"`)
	expectMessage(t, diags, 3, `got a list`)
	expectMessage(t, diags, 4, `keys in the document must be strings`)
	if len(doc.Tables) != 2 || doc.Tables["2"].Name != "e" || doc.Tables["posts"].Name != "f" {
		t.Errorf("only string keys are read: %v", doc.Tables)
	}
}
