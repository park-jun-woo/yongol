//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what pathClass — yongol 내장 model·serve(없어진 reject·flow·queue·auth는 잘못된 경로, tangstd/queue·auth는 Go 패키지)·자원 문서 패키지 ..(옛 ../<table>은 잘못된 경로)·사용자 코드 internal/<경로>·Go 패키지 논리 경로(tangstd/·tangdown/·모듈 아래)·잘못된 경로를 가르는지 본다
package tangdown

import "testing"

func TestPathClass(t *testing.T) {
	cases := map[string]string{
		"yongol/model":            classYongol,
		"yongol/serve":            classYongol,
		"yongol/apikey":           classYongol,
		"yongol/queue":            classBad,
		"yongol/auth":             classBad,
		pathQueue:                 classGo,
		"tangstd/auth":            classGo,
		"tangdown/x":              classGo,
		"pkg/ext":                 classGo,
		"yongol/reject":           classBad,
		"yongol/flow":             classBad,
		"..":                      classDoc,
		"../things":               classDoc,
		"../..":                   classDoc,
		"yongol/unknown":          classBad,
		"./x":                     classDoc,
		"/abs/x":                  classBad,
		"a b/c":                   classBad,
		"plain":                   classBad,
		"internal/pay":            classUser,
		"internal/notify/mail-v2": classUser,
		"internal/":               classBad,
		"internal//x":             classBad,
		"internal/../x":           classBad,
		"internal/_x":             classBad,
		"internal/x.":             classBad,
		"internal/my pay":         classBad,
	}
	for p, want := range cases {
		if got := pathClass(p); got != want {
			t.Errorf("pathClass(%q) = %q, want %q", p, got, want)
		}
	}
}
