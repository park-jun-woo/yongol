//ff:func feature=tgmo type=test control=iteration dimension=2
//ff:what fits — 판정 칸마다 encoding/json이 대표 Go 형에 대표 값을 받는가와 같고(convert.Fit 근거 확인), root는 거절·null은 맞음·표에 없으면 판정 안 함
package tgmo

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestFits(t *testing.T) {
	// The generated convert.Fit marshals the value and json.Unmarshals it
	// into the sqlc parameter; if that changes, the table must be redone.
	for path, want := range map[string]string{
		"../generate/templates/model.go.tmpl":   "convert.Fit(",
		"../generate/templates/convert.go.tmpl": "json.Unmarshal(raw, out)",
	} {
		src, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(src), want) {
			t.Fatalf("%s no longer has %q (err %v): fitTable must be checked again", path, want, err)
		}
	}
	// The Go type standing for each target kind (target_kind.go, sqlc
	// pgx/v5). numeric has no one Go type: float64 stands for it on its
	// judged cells only. json and unknown have only null and root judged.
	target := map[targetKind]func() any{
		targetInteger: func() any { return new(int64) },
		targetFloat:   func() any { return new(float64) },
		targetDecimal: func() any { return new(float64) },
		targetBool:    func() any { return new(bool) },
		targetString:  func() any { return new(string) },
		targetBytes:   func() any { return new([]byte) },
		targetArray:   func() any { return new([]string) },
		targetJSON:    func() any { return new(json.RawMessage) },
		targetUnknown: func() any { return new(any) },
	}
	value := map[valueKind]string{
		valueString: `"x"`, valueInteger: `7`, valueNumber: `1.5`, valueBool: `true`,
		valueObject: `{}`, valueArray: `["a"]`, valueNull: `null`,
	}
	kinds := []valueKind{valueUnknown, valueNull, valueString, valueInteger, valueNumber, valueBool, valueObject, valueArray, valueRoot}
	for tk, newTarget := range target {
		if _, inTable := fitTable[tk]; !inTable {
			t.Fatalf("target %q has no fitTable row", tk)
		}
		for _, vk := range kinds {
			raw, has := value[vk]
			checkFitCell(t, tk, vk, newTarget, raw, has)
		}
	}
	if len(fitTable) != len(target) {
		t.Fatalf("fitTable has %d rows, test knows %d", len(fitTable), len(target))
	}
	for _, c := range []struct {
		t targetKind
		v valueKind
	}{
		{targetInteger, valueNumber}, {targetDecimal, valueString}, {targetBytes, valueString}, {targetBytes, valueArray},
		{targetJSON, valueObject}, {targetJSON, valueString}, {targetUnknown, valueInteger},
		{targetString, valueUnknown}, {targetKind("xml"), valueString}, {targetKind("xml"), valueRoot},
	} {
		if _, judged := fits(c.t, c.v); judged {
			t.Errorf("fits(%q, %q) judged; want not judged", c.t, c.v)
		}
	}
}
