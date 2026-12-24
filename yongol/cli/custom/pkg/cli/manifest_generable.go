//ff:func feature=cli type=util control=sequence
//ff:what manifestGenerable — 명세 폴더의 manifest.yaml에 check 진단이 없으면 참(그 값에 기대는 app끼리의 대조를 돌려도 된다)
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func manifestGenerable(specs string) bool {
	return diagnostic.Generable(checkManifest(specs, true, checkOptions{}))
}
