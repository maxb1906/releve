package drivers

import "testing"

func TestCIMDate(t *testing.T) {
	for in, want := range map[string]string{"20230115000000.******+***": "2023-01-15", "6-21-2006": "2006-06-21", "2024-03-05T00:00:00Z": "2024-03-05"} {
		if got := CIMDate(in); got != want {
			t.Errorf("%s → %s", in, got)
		}
	}
}
