//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what appNames — 검사가 보는 app 이름: 블록을 적은 app과(specs 폴더를 알면) 올바른 이름의 app 폴더, 이름 순
package manifest

// appNames lists, sorted and once each, the declared app blocks and, when
// the specs folder is known (in.dir), every app folder with a valid name
// (AppDirs, AppName).
func appNames(in *input) []string {
	seen := map[string]bool{}
	for n := range in.m.Apps {
		seen[n] = true
	}
	if in.dir != "" {
		for _, n := range AppDirs(in.dir) {
			if AppName(n) == "" {
				seen[n] = true
			}
		}
	}
	return sortedKeys(seen)
}
