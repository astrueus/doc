package logging

import "testing"

func TestMaskSecret(t *testing.T) {
	cases := map[string]string{
		"":             "",
		"abc":          "***",
		"abcd":         "***",
		"abcde":        "abcd***",
		"9f3c2a7b11e0": "9f3c***",
		"令牌一二三四五":      "令牌一二***",
	}
	for in, want := range cases {
		if got := MaskSecret(in); got != want {
			t.Errorf("MaskSecret(%q) = %q, want %q", in, got, want)
		}
	}
}
