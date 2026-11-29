package result

import "testing"

func TestFormatP(t *testing.T) {
	cases := map[float64]string{
		0.0123456: "p = 0.01235",
		1:         "p = 1",
		3.2e-10:   "p = 3.2e-10",
		1e-301:    "p < 1e-300",
		0:         "p < 1e-300",
	}
	for in, want := range cases {
		if got := FormatP(in); got != want {
			t.Errorf("FormatP(%v) = %q, want %q", in, got, want)
		}
	}
}
