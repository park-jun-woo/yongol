//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateIOS — dir에 iPhone 앱의 Xcode 프로젝트와 App/의 Swift 소스를 쓰고, 이미 복사된 custom/의 소스를 빌드 대상에 넣는다
package generate

import "path/filepath"

// generateIOS writes the iPhone app of data to dir: an Xcode project and the
// Swift sources of App. The sources of data.Custom are in dir/custom already
// and become part of the target.
func generateIOS(dir string, data mobileData) error {
	project, err := iosProjectFor(data)
	if err != nil {
		return err
	}
	for _, name := range project.Sources {
		if err := renderTemplate("ios_"+name+".tmpl", filepath.Join(dir, "App", name), project); err != nil {
			return err
		}
	}
	return renderTemplate("ios_project.pbxproj.tmpl", filepath.Join(dir, data.Name+".xcodeproj", "project.pbxproj"), project)
}
