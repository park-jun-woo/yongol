//ff:func feature=ftoa type=test control=sequence
//ff:what featureOps — feature를 넘어 파일 순서로 펼치고, op 키 위치와 public 키 위치(없으면 op 항목 위치)를 단다
package ftoa

import "testing"

func TestFeatureOps(t *testing.T) {
	f := parseFeatures(t, `features:
  - id: a
    name: A
    desc: a
    ops:
      - op: GetA
        path: GET /a
        desc: a
        public: true
  - id: b
    name: B
    desc: b
    ops:
      - op: GetB
        path: GET /b
        desc: b
`)
	got := featureOps(f)
	if len(got) != 2 || got[0].ID != "GetA" || !got[0].Public || got[0].At.Line != 6 || got[0].At.Col != 9 || got[0].PublicAt.Line != 9 {
		t.Fatalf("first: %+v", got)
	}
	if got[1].ID != "GetB" || got[1].Public || got[1].At.Line != 14 || got[1].PublicAt.Line != 14 {
		t.Fatalf("second: %+v", got[1])
	}
}
