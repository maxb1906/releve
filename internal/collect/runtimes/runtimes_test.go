package runtimes

import "testing"

func TestDotNetRelease(t *testing.T) {
	if DotNetFrameworkFromRelease(533325) != "4.8.1" || DotNetFrameworkFromRelease(528372) != "4.8" || DotNetFrameworkFromRelease(394806) != "4.6.2" {
		t.Fatal("conversion Release")
	}
}

func TestVCRedist(t *testing.T) {
	cases := map[string][2]string{
		"Microsoft Visual C++ 2015-2022 Redistributable (x64) - 14.40.33810": {"2015-2022", "x64"},
		"Microsoft Visual C++ 2010  x86 Redistributable - 10.0.40219":        {"2010", "x86"},
		"Microsoft Visual C++ 2008 Redistributable - x64 9.0.30729.6161":     {"2008", "x64"},
		"Microsoft Visual C++ 2013 Redistributable (x86) - 12.0.40664":       {"2013", "x86"},
		"Microsoft Visual C++ 2019 X64 Minimum Runtime - 14.29.30139":        {"2015-2022", "x64"},
		"Microsoft Visual C++ 2005 Redistributable (x64)":                    {"2005", "x64"},
	}
	for in, want := range cases {
		f, a, _ := ParseVCRedist(in)
		if f != want[0] || a != want[1] {
			t.Errorf("%q → %s/%s", in, f, a)
		}
	}
}

func TestJava(t *testing.T) {
	r := ParseJavaRelease("IMPLEMENTOR=\"Eclipse Adoptium\"\nJAVA_VERSION=\"17.0.9\"\n")
	if r["JAVA_VERSION"] != "17.0.9" || JavaVendor(r["IMPLEMENTOR"], "") != "Eclipse Temurin" {
		t.Fatal(r)
	}
}
