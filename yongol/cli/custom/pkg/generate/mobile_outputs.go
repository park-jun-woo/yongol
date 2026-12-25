//ff:func feature=generate type=parser control=iteration dimension=2
//ff:what mobileOutputs — mobile을 선언한 app과 플랫폼마다 생성 값과 사용자 소스를 이름 순으로 읽는다. 아무것도 쓰지 않고, 지킬 수 없는 계약이면 오류
package generate

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// mobileOutputs reads the mobile projects of fs: one for each target of
// each app whose block declares mobile, none otherwise. It writes nothing,
// so a contract that cannot be honoured stops the generation before its
// first file.
func mobileOutputs(fs *yongol.Fullstack, eff *manifest.Effective) ([]mobileOutput, error) {
	if fs.Manifest == nil || fs.Manifest.Manifest == nil {
		return nil, nil
	}
	m := fs.Manifest.Manifest
	var out []mobileOutput
	for _, name := range slices.Sorted(maps.Keys(m.Apps)) {
		block := m.Apps[name]
		if block == nil || block.Mobile == nil {
			continue
		}
		data, err := mobileDataFor(fs, eff, name)
		if err != nil {
			return nil, err
		}
		for _, target := range slices.Sorted(slices.Values(block.Mobile.Targets)) {
			ext, ok := map[string]string{"android": ".kt", "ios": ".swift"}[target]
			if !ok {
				return nil, fmt.Errorf("%s.mobile.targets: unknown target %q", name, target)
			}
			files, err := mobileCustom(filepath.Join(fs.SpecsDir, name), target, ext)
			if err != nil {
				return nil, err
			}
			own := data
			own.Custom = slices.Sorted(maps.Keys(files))
			out = append(out, mobileOutput{Target: target, Data: own, Files: files})
		}
	}
	return out, nil
}
