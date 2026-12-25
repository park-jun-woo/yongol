//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateMobile — 모바일 프로젝트마다 <arts>/<플랫폼>/<app>에 사용자 소스를 custom/으로 복사하고 플랫폼 생성기를 부른다
package generate

import "path/filepath"

// generateMobile writes the projects of outputs, each into
// <arts>/<target>/<app>: first the user sources under custom/, then what
// the generator of the platform makes.
func generateMobile(outputs []mobileOutput, arts string) error {
	for _, o := range outputs {
		dir := filepath.Join(arts, o.Target, o.Data.Name)
		if err := writeFiles(filepath.Join(dir, "custom"), o.Files); err != nil {
			return err
		}
		generate := generateAndroid
		if o.Target == "ios" {
			generate = generateIOS
		}
		if err := generate(dir, o.Data); err != nil {
			return err
		}
	}
	return nil
}
