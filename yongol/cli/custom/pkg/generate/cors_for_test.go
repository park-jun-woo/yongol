//ff:func feature=generate type=test control=sequence
//ff:what corsFor 시험 — 꺼졌으면 nil, 켜졌으면 목록을 Go 식으로
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestCORSFor(t *testing.T) {
	if got := corsFor(&manifest.Manifest{}); got != nil {
		t.Errorf("no cors: %+v", got)
	}
	on := true
	m := &manifest.Manifest{Backend: manifest.Backend{CORS: &manifest.CORS{Enabled: &on, AllowOrigins: []string{"https://a"}, AllowCredentials: true, MaxAge: "1h"}}}
	want := &corsData{AllowOrigins: `[]string{"https://a"}`, AllowMethods: "[]string(nil)", AllowHeaders: "[]string(nil)", ExposeHeaders: "[]string(nil)", AllowCredentials: true, MaxAge: "1h"}
	if got := corsFor(m); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}
