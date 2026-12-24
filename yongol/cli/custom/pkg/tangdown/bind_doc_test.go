//ff:func feature=tangdown type=test-helper control=sequence
//ff:what bindDoc — 시험용 Document를 AST로 직접 만든다(모델·거절·외부·자원·나쁜 참조 포함)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// bindDoc returns a document of kind named subject whose AST declares the
// aliases 모델 (yongol/model), error (tangstd errors), 외부 (pkg/ext),
// 자원 (.., the resource documents) and 나쁜 (../things, the old file form). Callers fill Defs, Rules and Cases.
func bindDoc(kind Kind, subject string) *Document {
	return &Document{
		Path:   "services/x.md",
		Kind:   kind,
		Source: []byte("a\nb\nc\nd\ne\n"),
		AST: &ast.Document{
			Subject: subject,
			Sees: []ast.See{
				{Alias: "모델", Package: pathModel},
				{Alias: "error", Package: pathErrors},
				{Alias: "외부", Package: "pkg/ext"},
				{Alias: "자원", Package: pathServices},
				{Alias: "나쁜", Package: "../things"},
			},
		},
	}
}
