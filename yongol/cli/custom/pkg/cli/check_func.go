//ff:type feature=cli type=model
//ff:what checkFunc — PATH 하나를 파싱하고 단독 검사한 진단(PATH가 이 SSOT 꼴이 아닌 것도 그 SSOT의 진단)
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// checkFunc parses the SSOT at path (isDir tells a directory from a file)
// and runs its single-SSOT checks. Everything it finds is a diagnostic,
// including a path that cannot be read as this SSOT (for TANGDOWN a path
// outside every services/ directory, YGP-002).
type checkFunc func(path string, isDir bool, opt checkOptions) []diagnostic.Diagnostic
