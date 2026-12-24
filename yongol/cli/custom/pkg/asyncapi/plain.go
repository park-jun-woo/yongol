//ff:func feature=asyncapi type=util control=sequence
//ff:what plain — 수를 한 가지 표기로(1.0·1e0 → 1). JSON Schema에서 같은 const가 같은 글자가 되게 한다. 다른 값은 그대로
package asyncapi

import (
	"encoding/json"
	"math"
	"math/big"
	"strconv"
)

// plain gives equal numbers equal text. Integers keep every digit; numbers
// outside float64 stay as written.
func plain(v any) any {
	num, ok := v.(json.Number)
	if !ok {
		return v
	}
	f, err := num.Float64()
	if err != nil || math.IsInf(f, 0) {
		return num
	}
	if exact, ok := new(big.Rat).SetString(string(num)); ok && exact.IsInt() {
		return json.Number(exact.Num().String())
	}
	return json.Number(strconv.FormatFloat(f, 'g', -1, 64))
}
