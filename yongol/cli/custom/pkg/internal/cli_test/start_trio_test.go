//ff:func feature=cli type=test-helper control=sequence
//ff:what startTrio — trioSpecs의 변형 하나로 생성한 서버를 띄운다(startSpecs)
package cli_test

import "testing"

// startTrio builds the package pkg of the backend generated from a variant
// and runs it with args and env. A server without HTTP listens at ws only.
func startTrio(t *testing.T, variant, pkg string, args, env []string) *trioServer {
	t.Helper()
	return startSpecs(t, trioTree(t, trioVariants[variant]...), variant == "messages only", pkg, args, env)
}
