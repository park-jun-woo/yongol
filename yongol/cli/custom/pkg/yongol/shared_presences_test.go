//ff:func feature=orchestrator type=test control=sequence
//ff:what sharedPresences 시험 — manifest, dbs/(DDL), models/의 상태만 담는다
package yongol

import "testing"

func TestSharedPresences(t *testing.T) {
	got := sharedPresences(writeTree(t, accountFiles))
	if len(got) != 3 || got[KindManifest] != SSOTPopulated || got[KindDDL] != SSOTPopulated || got[KindModels] != SSOTPopulated {
		t.Fatalf("got %v", got)
	}
	none := sharedPresences(t.TempDir())
	if none[KindManifest] != SSOTAbsent || none[KindDDL] != SSOTAbsent {
		t.Fatalf("empty: %v", none)
	}
}
