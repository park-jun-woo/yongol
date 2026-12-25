//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileEntry — custom/<플랫폼> 바로 아래의 YongolApp만 시작 화면이 되고, 없거나 하위 폴더에 있거나 대소문자가 다르면 기본 화면이 그대로인지 확인한다
package generate

import (
	"strings"
	"testing"
)

func TestMobileEntry(t *testing.T) {
	const kotlin, swift = "package yongol.app\n", "import SwiftUI\n"
	const activity, app = "android/phone/app/src/main/kotlin/yongol/app/MainActivity.kt", "ios/phone/App/GatewayApp.swift"
	plain := mobileTree(t, "android, ios", nil)
	if !strings.Contains(plain[activity], "{ App(vault) }") || !strings.Contains(plain[app], "{ GatewayView() }") {
		t.Fatalf("the default screens are not the start:\n%s\n%s", plain[activity], plain[app])
	}
	for _, c := range []struct {
		name, android, ios string
		custom             bool
	}{
		{"root", "YongolApp.kt", "YongolApp.swift", true},
		{"below", "ui/YongolApp.kt", "ui/YongolApp.swift", false},
		{"case", "yongolapp.kt", "yongolapp.swift", false},
	} {
		got := mobileTree(t, "android, ios", map[string]string{"phone/custom/android/" + c.android: kotlin, "phone/custom/ios/" + c.ios: swift})
		wantActivity, wantApp := plain[activity], plain[app]
		if c.custom {
			wantActivity = strings.Replace(wantActivity, "        val vault = BearerVault(applicationContext)\n", "", 1)
			wantActivity = strings.Replace(wantActivity, "{ App(vault) }", "{ YongolApp() }", 1)
			wantApp = strings.Replace(wantApp, "{ GatewayView() }", "{ YongolApp() }", 1)
		}
		if got[activity] != wantActivity {
			t.Errorf("%s: MainActivity.kt:\n%s", c.name, got[activity])
		}
		if got[app] != wantApp {
			t.Errorf("%s: GatewayApp.swift:\n%s", c.name, got[app])
		}
	}
}
