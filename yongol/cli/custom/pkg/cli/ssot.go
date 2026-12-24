//ff:type feature=cli type=model
//ff:what ssot — CLI가 다루는 SSOT 하나(이름, PATH 설명, 코드 접두사, 문법서, 코드 목록, 읽기 코드, 검사 함수)
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// ssot is one SSOT as the CLI sees it. Everything it runs comes from the
// SSOT's package: the grammar text, the code list and the parse and check
// functions; the CLI only resolves PATH and prints.
type ssot struct {
	Name     string                       // CLI name: features, manifest, ..., ddl, models
	Title    string                       // one line for the overview
	Path     string                       // what PATH may be (help)
	Prefixes []string                     // SSOT prefixes of its codes (codePrefix: the letters before the kind letter, compared whole)
	Tailwind bool                         // check takes --tailwind
	Grammar  string                       // GRAMMAR.md of the package
	Codes    func() []diagnostic.CodeInfo // codes.yaml of the package (may hold other SSOTs' codes; Prefixes filters)
	ReadCode string                       // code of a PATH that cannot be read (FTP-001, OAP-001, ...)
	Check    checkFunc                    // parse + single-SSOT check of PATH
}
