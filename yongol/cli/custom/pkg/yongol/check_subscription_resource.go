//ff:func feature=orchestrator type=parser control=iteration dimension=1
//ff:what checkSubscriptionResource — 서비스 코드 생성에서 분리한 한국어 구독 문서 하나의 구조와 수신 사안을 검사한다
package yongol

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func checkSubscriptionResource(file string, data []byte) []diagnostic.Diagnostic {
	doc, ds := tangdown.Parse(file, data, tangdown.KindFlow, "ko")
	if len(ds) != 0 {
		return ds
	}
	bad := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: file, Line: 1, Col: 1}, Phase: diagnostic.PhaseParse,
		Level: diagnostic.LevelCheck, Code: tangdown.CodeLayout,
		Message: "embedded subscription must be a single policy.Subscription 수신 case using tangstd/expression",
		Advice:  "Keep service specifications under <app>/services/."}}
	var sections []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if header, ok := strings.CutPrefix(strings.TrimSpace(line), "## tangdown:"); ok {
			sections = append(sections, header)
		}
	}
	if !slices.Equal(sections, []string{"주제", "참조", "규칙", "사안"}) {
		return bad
	}
	a := doc.AST
	if a == nil || a.Package != "policy" || a.Subject != "Subscription" ||
		len(a.Sees) != 1 || a.Sees[0].Package != "tangstd/expression" || a.Sees[0].Alias != "비교" ||
		len(a.Defs)+len(a.AbstractCases)+len(a.Systems)+len(a.Provides)+len(a.Internals) != 0 ||
		len(a.Cases) != 1 || a.Cases[0].Name != "수신" || len(a.Cases[0].Execs)+len(a.Cases[0].Requires) != 0 ||
		len(a.Rules) == 0 || len(a.Rules) != len(a.Cases[0].Nodes) {
		return bad
	}
	for i, rule := range a.Rules {
		ref, node := rule.Using, a.Cases[0].Nodes[i]
		if ref == nil || ref.Alias != "비교" || (ref.Name != "Equals" && ref.Name != "IsTrue" && ref.Name != "HasKey") ||
			node.Name != rule.Name || node.Using != nil || node.Checking != nil {
			return bad
		}
	}
	// Each resource is registered independently, even when several use the same subject.
	doc.MountedDir = filepath.Join(filepath.Dir(file), a.Package)
	return tangdown.Check(&tangdown.Set{Docs: []*tangdown.Document{doc}})
}
