//ff:func feature=tgmo type=test control=sequence
//ff:what addKind — squash 이름으로 기록하고, 같은 꼴이면 그대로, 다른 꼴이 겹치면 모름
package tgmo

import "testing"

func TestAddKind(t *testing.T) {
	m := map[string]valueKind{}
	addKind(m, "user_id", valueInteger)
	if len(m) != 1 || m["userid"] != valueInteger {
		t.Fatalf("first: %v", m)
	}
	addKind(m, "UserId", valueInteger)
	if len(m) != 1 || m["userid"] != valueInteger {
		t.Fatalf("same kind: %v", m)
	}
	addKind(m, "user-id", valueString)
	if len(m) != 1 || m["userid"] != valueUnknown {
		t.Fatalf("other kind: %v", m)
	}
	addKind(m, "user_id", valueInteger)
	if m["userid"] != valueUnknown {
		t.Fatalf("after unknown: %v", m)
	}
	addKind(m, "title", valueString)
	if len(m) != 2 || m["title"] != valueString {
		t.Fatalf("second name: %v", m)
	}
}
