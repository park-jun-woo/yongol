//ff:func feature=generate type=test control=sequence
//ff:what rateLimitsFor 시험 — op 이름 순, 기간은 time.Duration 식, 잘못된 기간은 오류
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestRateLimitsFor(t *testing.T) {
	got, err := rateLimitsFor(map[string]*manifest.RateLimit{"Signup": {Rate: 5, Period: "1m"}, "Login": {Rate: 3, Period: "1s", Key: "ip"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []rateData{{"Login", 3, "time.Duration(1000000000)"}, {"Signup", 5, "time.Duration(60000000000)"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got, err := rateLimitsFor(nil); got != nil || err != nil {
		t.Errorf("none: %v, %v", got, err)
	}
	if _, err := rateLimitsFor(map[string]*manifest.RateLimit{"X": {Rate: 1, Period: "soon"}}); err == nil {
		t.Error("bad period: want an error")
	}
}
