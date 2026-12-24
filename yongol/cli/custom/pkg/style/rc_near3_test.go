//ff:func feature=style type=test-helper control=sequence
//ff:what 세 채널 값이 허용 오차 안에서 같은지 본다
package style

import "math"

// rcNear3 reports whether a and b agree in every channel within tol.
func rcNear3(a, b [3]float64, tol float64) bool {
	return math.Abs(a[0]-b[0]) <= tol && math.Abs(a[1]-b[1]) <= tol && math.Abs(a[2]-b[2]) <= tol
}
