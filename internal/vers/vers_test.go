package vers

import "testing"

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"8.0.11", "8.0.2", 1}, {"1.8.0_392", "1.8.0_401", -1}, {"17.0.9+9", "17.0.9", 0},
		{"14.40.33810.0", "14.38.33135.0", 1}, {"", "1", -1},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q,%q)=%d", c.a, c.b, got)
		}
	}
	if JavaMajor("1.8.0_392") != 8 || JavaMajor("21.0.2") != 21 || MajorMinor("8.0.11") != "8.0" {
		t.Fatal("majeures")
	}
}
