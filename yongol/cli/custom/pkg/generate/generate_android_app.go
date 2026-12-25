//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAndroid — 앱 하나의 Android 프로젝트(Gradle·매니페스트·Kotlin)를 dir에 쓴다. custom/은 읽지도 바꾸지도 않는다
package generate

import "path/filepath"

// generateAndroid writes the Gradle project of one app into dir. The Kotlin
// sources the caller copied to dir/custom are compiled with it and stay as
// they are.
func generateAndroid(dir string, data mobileData) error {
	main := filepath.Join("app", "src", "main")
	kotlin := filepath.Join(main, "kotlin", "yongol", "app")
	for _, f := range [][2]string{
		{"android_settings.gradle.kts.tmpl", "settings.gradle.kts"},
		{"android_build.gradle.kts.tmpl", "build.gradle.kts"},
		{"android_gradle.properties.tmpl", "gradle.properties"},
		{"android_gradle_wrapper.properties.tmpl", filepath.Join("gradle", "wrapper", "gradle-wrapper.properties")},
		{"android_app_build.gradle.kts.tmpl", filepath.Join("app", "build.gradle.kts")},
		{"android_manifest.xml.tmpl", filepath.Join(main, "AndroidManifest.xml")},
		{"android_strings.xml.tmpl", filepath.Join(main, "res", "values", "strings.xml")},
		{"android_extraction_rules.xml.tmpl", filepath.Join(main, "res", "xml", "data_extraction_rules.xml")},
		{"android_contract.kt.tmpl", filepath.Join(kotlin, "Contract.kt")},
		{"android_api_client.kt.tmpl", filepath.Join(kotlin, "ApiClient.kt")},
		{"android_ws_client.kt.tmpl", filepath.Join(kotlin, "WsClient.kt")},
		{"android_bearer_vault.kt.tmpl", filepath.Join(kotlin, "BearerVault.kt")},
		{"android_web_screen.kt.tmpl", filepath.Join(kotlin, "WebScreen.kt")},
		{"android_http_screen.kt.tmpl", filepath.Join(kotlin, "HttpScreen.kt")},
		{"android_ws_screen.kt.tmpl", filepath.Join(kotlin, "WsScreen.kt")},
		{"android_main_activity.kt.tmpl", filepath.Join(kotlin, "MainActivity.kt")},
	} {
		if err := renderTemplate(f[0], filepath.Join(dir, f[1]), androidData{data}); err != nil {
			return err
		}
	}
	return nil
}
