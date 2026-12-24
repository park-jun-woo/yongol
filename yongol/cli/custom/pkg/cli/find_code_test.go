//ff:func feature=cli type=test control=sequence
//ff:what findCode — 코드가 속한 SSOT(ddl·models는 접두사로 나뉨), 교차 코드는 그 교차 패키지, yongl 자체 코드는 cli, 사용자 코드(TS)는 tsCode, 없으면 nil
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/ft-oa"
	"github.com/park-jun-woo/yongol/pkg/mo-pg"
)

func TestFindCode(t *testing.T) {
	if s, c := findCode("MOV-001"); s == nil || s.Name != "models" || c.Code != "MOV-001" {
		t.Errorf("MOV-001: %v %v", s, c)
	}
	if s, c := findCode("PGV-001"); s == nil || s.Name != "ddl" || c.Summary == "" {
		t.Errorf("PGV-001: %v %v", s, c)
	}
	if s, c := findCode(ftoa.CodeFTOAV001); s == nil || s.Name != "ft-oa" || c.Summary == "" {
		t.Errorf("FTOAV-001: %v %v", s, c)
	}
	if s, c := findCode(mopg.CodeMOPGL001); s == nil || s.Name != "mo-pg" || c.Code != mopg.CodeMOPGL001 {
		t.Errorf("MOPGL-001: %v %v", s, c)
	}
	if s, c := findCode("YGC-001"); s != &cli || c.Code != CodeUnknownCommand {
		t.Errorf("YGC-001: %v %v", s, c)
	}
	if s, c := findCode("TSV-011"); s != &tsCode || c.Code != "TSV-011" || c.Fix == "" {
		t.Errorf("TSV-011: %v %v", s, c)
	}
	if s, _ := findCode("FTP-999"); s != nil {
		t.Errorf("unknown found in %s", s.Name)
	}
}
