//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what 진단은 각 업무의 호출에서 도달하는 사안과 이름이 일치해야 하며 안내 항목은 판정이 없어도 된다
package tangdown

import (
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDocumentDiagnosticDiags(t *testing.T) {
	const checks = "## tangdown:Subject\n- this document is `Checks` of `files`\n\n" +
		"## tangdown:Cases\n- in case of `issues`\n  1. `single` is a general rule checking `F1`\n" +
		"- in case of `F1`\n  1. `condition` is a general rule\n"
	const head = "## tangdown:Subject\n- this document is `Validate` of `files`\n\n" +
		"## tangdown:See\n- see `diag` from `tangstd/diagnostic`\n\n" +
		"## tangdown:Provides\n- provides `Validate`\n"
	const begin = "  1. do `diag`.`Begin` with {catalog: ctx[\"request\"][\"catalog\"]} into {codes: ctx[\"codes\"], findings: ctx[\"findings\"]}\n"
	const emit = "  2. for each `file` in ctx[\"files\"]\n    1. do `diag`.`FromJudgment` with {code: \"F1\", result: judgments[\"F1\"], catalog: ctx[\"codes\"], findings: ctx[\"findings\"]} when `issues`\n"
	active := features.DiagnosticEntry{Code: "F1", Severity: "ERROR"}
	guide := features.DiagnosticEntry{Code: "G1", Severity: "guidance"}
	entries := []features.DiagnosticEntry{active, guide}
	other := features.DiagnosticEntry{Code: "F2", Severity: "WARNING"}
	cases, ds := Parse("services/files/Checks.md", []byte(checks), KindFlow, "en")
	if len(ds) > 0 {
		t.Fatal(ds)
	}
	for _, tc := range []struct {
		name, body string
		entries    []features.DiagnosticEntry
		want       string
	}{
		{"reachable", begin + emit, entries, ""},
		{"guidance only", "  1. `files` is required\n", []features.DiagnosticEntry{guide}, ""},
		{"absent list", begin + emit, nil, "no diagnostics"},
		{"missing output", begin, entries, "never emits"},
		{"missing Begin", strings.Replace(emit, "2.", "1.", 1), entries, "preceding"},
		{"wrong input", strings.Replace(begin, "catalog\"]", "wrong\"]", 1) + emit, entries, "must read"},
		{"undeclared output", begin + emit, []features.DiagnosticEntry{other}, "undeclared"},
		{"guidance output", begin + strings.ReplaceAll(emit, "F1", "G1"), entries, "guidance"},
		{"literal mismatch", begin + strings.Replace(emit, "F1", "F2", 1), []features.DiagnosticEntry{active, other}, `requires result judgments["F2"]`},
		{"verdict only", begin + strings.Replace(emit, `judgments["F1"]`, `judgments["F1"]["verdict"]`, 1), entries, "requires result"},
		{"unjudged", begin + strings.Replace(emit, " when `issues`", "", 1), entries, "no reachable"},
		{"unknown case", begin + strings.ReplaceAll(emit, "F1", "F2"), []features.DiagnosticEntry{other}, "no reachable"},
		{"dynamic code", begin + strings.Replace(emit, `"F1"`, `ctx["code"]`, 1), entries, "literal code"},
	} {
		d, ds := Parse("services/files/Validate.md", []byte(head+tc.body), KindFlow, "en")
		if len(ds) > 0 {
			t.Fatalf("%s: %v", tc.name, ds)
		}
		f := &features.Document{Features: []features.Feature{{ID: "files", Ops: []features.Op{{OperationID: "Validate", Diagnostics: tc.entries}}}}}
		got := CheckOps(&Set{Docs: []*Document{d, cases}}, f)
		found := slices.ContainsFunc(got, func(d diagnostic.Diagnostic) bool {
			return d.Code == CodeOpDocument && strings.Contains(d.Message, tc.want)
		})
		if tc.want == "" && len(got) != 0 || tc.want != "" && !found {
			t.Errorf("%s: got %+v, want %q", tc.name, got, tc.want)
		}
	}
}
