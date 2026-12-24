//ff:func feature=features type=test control=sequence
//ff:what dataRefs·구독 data 규칙 — 처리기의 data·transaction이 op와 같은 규칙(FTV-012, FTV-014, FTV-024, FTL-010)을 받고 usedTables에 든다
package features

import (
	"strings"
	"testing"
)

func TestDataRefs(t *testing.T) {
	doc := pubsubFeatures(t)
	refs := dataRefs(doc)
	if len(refs) != 6 || refs[0].What != "op" || refs[1].What != "handle" || refs[1].Name != "OnWorkflowExecuted" || refs[1].Path != "features[1].topics[0]" {
		t.Fatalf("refs: %+v", refs)
	}
	got := ft13DataTableRef(doc)
	expectFindings(t, got, "features[1].topics[0].data.ghosts")
	if !strings.Contains(got[0].Message, `handle "OnWorkflowExecuted" uses table "ghosts"`) {
		t.Errorf("ft13: %s", got[0].Message)
	}
	expectFindings(t, ft15CRUDValue(doc), "features[1].topics[0].data.ghosts")
	expectFindings(t, ft34TransactionTrue(doc), "features[1].topics[1].transaction")
	expectFindings(t, ft35TransactionNoWrites(doc), "features[1].topics[2].transaction")
	if !usedTables(doc)["webhook_deliveries"] {
		t.Error("usedTables: topic data not counted")
	}
	expectFindings(t, ft08FeatureWithoutOps(doc))
}
