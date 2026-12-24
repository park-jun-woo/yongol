//ff:type feature=tangdown type=model
//ff:what Kind — 프로파일 문서 종류(자원 문서, 흐름 문서)
package tangdown

// Kind is the profile document kind, decided by where the file sits under
// <specs>/services (see GRAMMAR.md).
type Kind string

// Document kinds.
const (
	KindResource Kind = "resource" // services/<table>.md: the shared cases of one table (transitions and general shared judgments)
	KindFlow     Kind = "flow"     // services/<feature>/<Name>.md: one operation or one subscriber
)
