//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what featuresPathProblem — .yaml 파일·폴더(끝 / 하나 허용)는 통과, specs 자신·manifest.yaml·.yml·대문자 확장자·다른 확장자·나쁜 경로는 까닭
package manifest

import (
	"strings"
	"testing"
)

func TestFeaturesPathProblem(t *testing.T) {
	cases := map[string]string{
		"features.yaml":           "",
		"catalog/Features.yaml":   "",
		"specs/features.yml":      ".yaml file, or",
		"catalog/Features.YAML":   ".yaml file, or",
		"manifest.yaml":           "reserved",
		"sub/manifest.yaml":       "reserved",
		"manifest.yaml/":          "",
		"features":                "",
		"features/":               "",
		"features.d/":             "",
		"/":                       "app folder itself",
		".":                       "app folder itself",
		"./":                      "app folder itself",
		"features.json":           ".yaml file, or",
		"features//":              "write \"features\"",
		"./features":              "write \"features\"",
		"../features/":            "leaves",
		"https://x/features.yaml": "URL",
		"/srv/features":           "absolute",
	}
	for p, want := range cases {
		got := featuresPathProblem(p)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("featuresPathProblem(%q) = %q, want containing %q", p, got, want)
		}
	}
}
