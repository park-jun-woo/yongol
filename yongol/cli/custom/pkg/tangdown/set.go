//ff:type feature=tangdown type=model
//ff:what Set — specs/services 아래 프로파일 문서 전체(경로 순)
package tangdown

// Set holds every profile document under <specs>/services in path order.
// Documents that failed to parse are kept with a nil AST so callers see
// every file.
type Set struct {
	Docs []*Document
}
