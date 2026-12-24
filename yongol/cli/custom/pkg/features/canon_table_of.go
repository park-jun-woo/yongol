//ff:func feature=features type=util control=sequence
//ff:what canonTableOf — 테이블 하나를 해시용 꼴로(관계 목록 정렬 사본, 시작 상태, 상태 → 정렬한 다음 상태)
package features

// canonTableOf normalizes table key for hashing.
func canonTableOf(key string, t Table) canonTable {
	return canonTable{Key: key, Name: t.Name, HasMany: sortedCopy(t.HasMany), BelongsTo: sortedCopy(t.BelongsTo), Initial: initialState(t.States), States: canonStates(t.States)}
}
