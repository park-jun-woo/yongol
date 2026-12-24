//ff:func feature=features type=test control=sequence
//ff:what FTV-013 — features가 비면 features 키 하나를 찾고, 있으면 아무것도 찾지 않는다
package features

import "testing"

func TestFt14NoFeatures(t *testing.T) {
	expectFindings(t, ft14NoFeatures(mustParse(t, "features: []\n")), "features")
	expectFindings(t, ft14NoFeatures(mustParse(t, "tables: {}\n")), "features")
	expectFindings(t, ft14NoFeatures(mustParse(t, exampleFeatures())))
}
