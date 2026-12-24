//ff:type feature=tangdown type=model
//ff:what Document — 프로파일 문서 하나(경로, 종류, 원문, tangdown AST, 주제 줄)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// Document is one TANGDOWN profile document. AST is the tangdown AST in the
// surface language of the project (codec/ko or codec/en); it is nil when tangdown could not parse the
// file. Lines and columns in the AST are tangdown's 1-based source positions
// (ast.Span; the subject is AST.SubjectSpan); where tangdown gives no column
// the first non-blank byte of the statement line in Source is used.
type Document struct {
	OpenCLI      bool
	servicesRoot string
	// MountedDir is the consumer package folder for inherited source files.
	MountedDir string
	// Imports binds a composed workflow's aliases to local Go module paths.
	Imports map[string]string
	Path    string        // file path as given to Parse
	Kind    Kind          // resource or flow
	Source  []byte        // authored bytes
	AST     *ast.Document // nil when parsing failed
}
