//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what mxParseSize — 단위·대소문자, 못 읽는 까닭(빈 값, strconv 원문, 음수, 넘침)을 확인한다
package manifest

import "testing"

func TestMxParseSize(t *testing.T) {
	good := map[string]int64{"1024": 1024, "1KB": 1000, "1kib": 1024, "2 MiB": 2 << 20, "3GB": 3000000000, "1TiB": 1 << 40, "5B": 5}
	for s, want := range good {
		if got, problem := mxParseSize(s); problem != "" || got != want {
			t.Errorf("%q: got %d, %q; want %d", s, got, problem, want)
		}
	}
	bad := map[string]string{
		"":             "empty",
		"10M":          `strconv.ParseInt: parsing "10M": invalid syntax`,
		"1.5MiB":       `strconv.ParseInt: parsing "1.5": invalid syntax`,
		"-1":           "negative",
		"9999999999TB": "overflows int64",
	}
	for s, want := range bad {
		if got, problem := mxParseSize(s); got != 0 || problem != want {
			t.Errorf("%q: got %d, %q; want %q", s, got, problem, want)
		}
	}
}
