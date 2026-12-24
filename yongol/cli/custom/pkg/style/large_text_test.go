//ff:func feature=style type=test control=iteration dimension=1
//ff:what largeText — 선언된 --text-* 크기가 24px 이상이거나 18.66px 이상에 굵기 700 이상이면 큰 글자, 크기를 모르면 보통 글자
package style

import "testing"

func TestLargeText(t *testing.T) {
	s := mustParse(t, "@theme {\n"+
		"  --text-sm: 14px;\n"+
		"  --text-lg: 18.66px;\n"+
		"  --text-2xl: 1.5rem;\n"+
		"  --text-odd: 2em;\n"+
		"  --font-weight-bold: 700;\n"+
		"  --font-weight-normal: 400;\n"+
		"}\n"+
		"@layer components {\n"+
		"  .a { @apply text-sm; }\n"+
		"  .b { @apply text-2xl; }\n"+
		"  .c { @apply text-lg; }\n"+
		"  .d { @apply text-lg font-bold; }\n"+
		"  .e { @apply text-lg font-normal; }\n"+
		"  .f { @apply bg-ink text-ink; }\n"+
		"  .g { @apply text-odd font-bold; }\n"+
		"  .h { @apply text-sm dark:text-2xl hover:text-lg dark:hover:font-bold; }\n"+
		"}\n")
	cases := []struct {
		comp int
		ctx  string
		want bool
	}{
		{0, "", false},
		{1, "", true},
		{2, "", false},
		{3, "", true},
		{4, "", false},
		{5, "", false},
		{6, "", false},
		{7, "", false},
		{7, "dark", true},
		{7, "hover", false},
		{7, "dark:hover", true},
	}
	for _, b := range []struct {
		ratio, px, weight float64
		low               bool
	}{
		{3, 18.659, 700, true}, {3, 18.66, 699, true}, {3, 18.66, 700, false}, {3, 23.999, 400, true}, {3, 24, 400, false}, {2.999, 24, 400, true}, {4.5, 14, 400, false},
	} {
		if lowContrast("", b.ratio, b.px, b.weight) != b.low {
			t.Errorf("contrast boundary %+v", b)
		}
	}
	for _, tc := range cases {
		c := s.Components[tc.comp]
		px, weight := textMetrics(c, tc.ctx, s.Tokens)
		if got := !lowContrast(tc.ctx, 3, px, weight); got != tc.want {
			t.Errorf("largeText(.%s, %q) = %v, want %v", c.Name, tc.ctx, got, tc.want)
		}
	}
}
