//ff:func feature=generate type=util control=iteration dimension=1
//ff:what bodyFor — 요청 한도에서 본문이 나눠 쓰는 메모리 자리의 크기를 정한다
package generate

// bodyFor returns the values of the request reading code of package pkg.
// The largest body of p always finds room beside others as received. The
// room for values lets a server with body_limit 1 MiB live in 128 MiB when
// GOMEMLIMIT is set; two bodies of plain text at the limit fit whatever the limit
// is. A body that would take more than all of it takes all, alone.
func bodyFor(p httpPolicy, pkg string) bodyData {
	largest := max(p.Body, p.Multipart)
	for _, o := range p.Overrides {
		largest = max(largest, o[0], o[1])
	}
	const base = 1 << 50 // beyond any memory; keeps the sums in int64
	return bodyData{Package: pkg, Raw: 8<<20 + min(largest, base), Values: 32<<20 + 4*min(p.Body, base)}
}
