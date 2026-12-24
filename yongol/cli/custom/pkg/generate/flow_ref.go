//ff:type feature=generate type=model
//ff:what flowRef — op 문서에서 생성한 업무 do 함수의 자리(import 경로, 별칭, 함수 이름)
package generate

// flowRef locates the do func tangdown generated for one operation document:
// the generated package's import path, the alias the bridge imports it as,
// the function name, and whether the bridge runs it in a transaction.
type flowRef struct {
	Import      string
	Alias       string
	Func        string
	Tx          bool
	UsageError  bool   // the help workflow explicitly reads the parser failure
	Catalog     string // YAML for diagnostic.Begin, scoped to this operation
	CatalogHelp string // includes guidance and executable diagnostics
}
