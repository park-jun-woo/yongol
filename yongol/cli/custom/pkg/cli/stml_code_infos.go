//ff:func feature=cli type=accessor control=sequence
//ff:what stmlCodeInfos — stml 모듈 codes.yaml의 코드 전부(stml SSOT 항목의 Codes)
package cli

import (
	"github.com/park-jun-woo/stml"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// stmlCodeInfos returns stml.CodeInfos for the stml SSOT entry (codes,
// explain).
func stmlCodeInfos() []diagnostic.CodeInfo { return stml.CodeInfos }
