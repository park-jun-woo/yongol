//ff:func feature=manifest type=test control=sequence
//ff:what mh09FeaturesPath — 안 쓰면·파일·폴더는 통과, 다른 확장자(.yml 포함)·manifest.yaml·specs 밖·specs 자신은 features 키에서 걸린다
package manifest

import "testing"

func TestMh09FeaturesPath(t *testing.T) {
	expectFindings(t, mh09FeaturesPath(testInput(t, "kind: Project\n")))
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: features.yaml\n")))
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: features/\n")))
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: catalog\n")))
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: features.json\n")), "features")
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: features.yml\n")), "features")
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: manifest.yaml\n")), "features")
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: ../features\n")), "features")
	expectFindings(t, mh09FeaturesPath(testInput(t, "features: ./\n")), "features")
	for _, path := range []string{"/", "dir//", "dir/", "a.b/", "a.b", "manifest.yaml", "a/manifest.yaml/", "a/test.yaml", "a/./b", "C:/a", "../x", "http://example.com", "data:abc", "abc\\x", "./", ".yaml", "foo.yml", ""} {
		in := &input{m: &Manifest{Features: path, Metadata: Metadata{Logo: path}}}
		if got := len(mh09FeaturesPath(in)) > 0; got != (path != "" && featuresPathProblem(path) != "") {
			t.Errorf("MFV-057 changed for %q", path)
		}
		if got := len(mh07BrandPath(in)) > 0; got != (path != "" && brandPathProblem(path) != "") {
			t.Errorf("MFV-054 changed for %q", path)
		}
	}
}
