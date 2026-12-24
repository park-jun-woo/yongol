//go:build ignore

// 지울 파일: FTL-011 은퇴(빈 desc는 FTV-008이 잡는다). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=features type=test control=sequence
//ff:what FTL-011 — transaction: false인데 desc가 빈 op를 찾고, desc가 있는 false·desc가 빈 true·transaction이 없는 op는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt36TransactionNoDesc(t *testing.T) {
	doc := mustParse(t, `features:
  - id: visit
    name: 방문
    ops:
      - op: CountVisit
        path: POST /visits
        data: {visits: C}
        transaction: false
      - op: LogVisit
        path: POST /visits/log
        desc: 기록 하나만 쓰므로 바로 커밋한다
        data: {visits: C}
        transaction: false
      - op: CreateVisit
        path: POST /visits/new
        data: {visits: C}
        transaction: true
      - op: DeleteVisit
        path: DELETE /visits
        data: {visits: D}
`)
	got := ft36TransactionNoDesc(doc)
	expectFindings(t, got, "features[0].ops[0].transaction")
	if !strings.Contains(got[0].Message, `op "CountVisit" writes transaction: false but has no desc`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
