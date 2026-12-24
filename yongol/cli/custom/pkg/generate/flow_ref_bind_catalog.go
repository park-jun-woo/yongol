//ff:func feature=generate type=util control=iteration dimension=1
//ff:what bindCatalog — 업무에는 실행용 진단만 전달하고 CLI 도움말에는 안내 항목도 포함한다.
package generate

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/features"
	"gopkg.in/yaml.v3"
)

func (f *flowRef) bindCatalog(entries []features.DiagnosticEntry) error {
	var help strings.Builder
	var runtime []features.DiagnosticEntry
	for _, e := range entries {
		fmt.Fprintf(&help, "\n  %-4s %-10s %s", e.Code, e.Severity, e.Summary)
		if e.Severity != "guidance" {
			runtime = append(runtime, features.DiagnosticEntry{Code: e.Code, Severity: e.Severity, Summary: e.Summary, Message: e.Message})
		}
	}
	raw, err := yaml.Marshal(runtime)
	if err != nil {
		return err
	}
	f.Catalog = string(raw)
	f.CatalogHelp = help.String()
	return nil
}
