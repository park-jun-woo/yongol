//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what tableName — 스키마 이름을 snake_case 복수 테이블 이름으로(약어 묶음, 불규칙 복수 포함)
package oapg

import "testing"

func TestTableName(t *testing.T) {
	cases := map[string]string{
		"User":                "users",
		"Building":            "buildings",
		"BuildingTransaction": "building_transactions",
		"SmsParsingRule":      "sms_parsing_rules",
		"TOTPSetting":         "totp_settings",
		"Unit2Photo":          "unit2_photos",
		"Category":            "categories",
		"Person":              "people",
	}
	for in, want := range cases {
		if got := tableName(in); got != want {
			t.Errorf("tableName(%q) = %q, want %q", in, got, want)
		}
	}
}
