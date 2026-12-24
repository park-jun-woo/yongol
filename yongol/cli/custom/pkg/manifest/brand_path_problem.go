//ff:func feature=manifest type=util control=sequence
//ff:what brandPathProblem — 브랜드 이미지 경로가 specs 안의 깨끗한 상대 경로가 아닌 까닭(없으면 "")
package manifest

// brandPathProblem says why p is not a clean slash-separated path inside
// the specs root, or "" when it is (specsPathProblem). URLs are refused
// with an image-specific hint: the generator copies the asset into the
// build.
func brandPathProblem(p string) string {
	if isURL(p) {
		return "is a URL; put the image in the specs folder and give its relative path"
	}
	return specsPathProblem(p)
}
