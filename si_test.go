package humanize

import (
	"math"
	"testing"
)

func TestSI(t *testing.T) {
	tests := []struct {
		name      string
		num       float64
		formatted string
	}{
		{"e-30", 1e-30, "1 qF"},
		{"e-27", 1e-27, "1 rF"},
		{"e-24", 1e-24, "1 yF"},
		{"e-21", 1e-21, "1 zF"},
		{"e-18", 1e-18, "1 aF"},
		{"e-15", 1e-15, "1 fF"},
		{"e-12", 1e-12, "1 pF"},
		{"e-12", 2.2345e-12, "2.2345 pF"},
		{"e-12", 2.23e-12, "2.23 pF"},
		{"e-11", 2.23e-11, "22.3 pF"},
		{"e-10", 2.2e-10, "220 pF"},
		{"e-9", 2.2e-9, "2.2 nF"},
		{"e-8", 2.2e-8, "22 nF"},
		{"e-7", 2.2e-7, "220 nF"},
		{"e-6", 2.2e-6, "2.2 µF"},
		{"e-6", 1e-6, "1 µF"},
		{"e-5", 2.2e-5, "22 µF"},
		{"e-4", 2.2e-4, "220 µF"},
		{"e-3", 2.2e-3, "2.2 mF"},
		{"e-2", 2.2e-2, "22 mF"},
		{"e-1", 2.2e-1, "220 mF"},
		{"e+0", 2.2e-0, "2.2 F"},
		{"e+0", 2.2, "2.2 F"},
		{"e+1", 2.2e+1, "22 F"},
		{"0", 0, "0 F"},
		{"e+1", 22, "22 F"},
		{"e+2", 2.2e+2, "220 F"},
		{"e+2", 220, "220 F"},
		{"e+3", 2.2e+3, "2.2 kF"},
		{"e+3", 2200, "2.2 kF"},
		{"e+4", 2.2e+4, "22 kF"},
		{"e+4", 22000, "22 kF"},
		{"e+5", 2.2e+5, "220 kF"},
		{"e+6", 2.2e+6, "2.2 MF"},
		{"e+6", 1e+6, "1 MF"},
		{"e+3 plus ulp", 1000.0000000000001, "1 kF"},
		{"e+9 plus ulp", 1.0000000000000002e9, "1 GF"},
		{"e+3 minus ulp", math.Nextafter(1000, 0), "1 kF"},
		{"e+3 rounds up", 999.9999996, "1 kF"},
		{"e+3 rounds down", 999.9999994, "999.999999 F"},
		{"e+15 minus ulp", 999999999999999.9, "1 PF"},
		{"e+7", 2.2e+7, "22 MF"},
		{"e+8", 2.2e+8, "220 MF"},
		{"e+9", 2.2e+9, "2.2 GF"},
		{"e+10", 2.2e+10, "22 GF"},
		{"e+11", 2.2e+11, "220 GF"},
		{"e+12", 2.2e+12, "2.2 TF"},
		{"e+15", 2.2e+15, "2.2 PF"},
		{"e+18", 2.2e+18, "2.2 EF"},
		{"e+21", 2.2e+21, "2.2 ZF"},
		{"e+24", 2.2e+24, "2.2 YF"},
		{"e+27", 2.2e+27, "2.2 RF"},
		{"e+30", 2.2e+30, "2.2 QF"},

		// special case
		{"1F", 1000 * 1000, "1 MF"},
		{"1F", 1e6, "1 MF"},

		// negative number
		{"-100 F", -100, "-100 F"},
	}

	for _, test := range tests {
		got := SI(test.num, "F")
		if got != test.formatted {
			t.Errorf("On %v (%v), got %v, wanted %v",
				test.name, test.num, got, test.formatted)
		}

		gotf, gotu, err := ParseSI(test.formatted)
		if err != nil {
			t.Errorf("Error parsing %v (%v): %v", test.name, test.formatted, err)
			continue
		}

		if math.Abs(1-(gotf/test.num)) > 0.01 {
			t.Errorf("On %v (%v), got %v, wanted %v (±%v)",
				test.name, test.formatted, gotf, test.num,
				math.Abs(1-(gotf/test.num)))
		}
		if gotu != "F" {
			t.Errorf("On %v (%v), expected unit F, got %v",
				test.name, test.formatted, gotu)
		}
	}

	// Parse error
	gotf, gotu, err := ParseSI("x1.21JW") // 1.21 jigga whats
	if err == nil {
		t.Errorf("Expected error on x1.21JW, got %v %v", gotf, gotu)
	}
}

func TestSIWithDigits(t *testing.T) {
	tests := []struct {
		name      string
		num       float64
		digits    int
		formatted string
	}{
		{"e-12", 2.234e-12, 0, "2 pF"},
		{"e-12", 2.234e-12, 1, "2.2 pF"},
		{"e-12", 2.234e-12, 2, "2.23 pF"},
		{"e-12", 2.234e-12, 3, "2.234 pF"},
		{"e-12", 2.234e-12, 4, "2.234 pF"},
	}

	for _, test := range tests {
		got := SIWithDigits(test.num, test.digits, "F")
		if got != test.formatted {
			t.Errorf("On %v (%v), got %v, wanted %v",
				test.name, test.num, got, test.formatted)
		}
	}
}

func BenchmarkParseSI(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ParseSI("2.2346ZB")
	}
}

// The Greek letter mu (U+03BC) looks identical to the SI micro sign
// (U+00B5) and is often typed instead. ParseSI should accept it.
func TestParseSIGreekMu(t *testing.T) {
	got, unit, err := ParseSI("2.2 μF")
	if err != nil {
		t.Fatalf("ParseSI(Greek mu) returned err: %v", err)
	}
	if unit != "F" {
		t.Errorf("unit = %q, want %q", unit, "F")
	}
	if math.Abs(1-(got/2.2e-6)) > 0.01 {
		t.Errorf("got %v, want ~2.2e-6", got)
	}
}

// There was a report that zeroes were being truncated incorrectly
func TestBug106(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{20.0, "20 U"},
		{200.0, "200 U"},
	}

	for _, test := range tests {
		if got := SIWithDigits(test.in, 0, "U"); got != test.want {
			t.Errorf("on %f got %v, want %v", test.in, got, test.want)
		}
	}
}

// A magnitude with no prefix to name it must not lose the magnitude.
//
// siPrefixTable spans 10^-30 to 10^30. Beyond it the exponent lookup missed,
// so the prefix came back as the empty string while the value stayed scaled
// for the prefix that was never returned. Nothing errored: ComputeSI just
// answered a number that was wrong by up to 10^300, and SI printed it.
// The electron mass, 9.109e-31 kg, formatted as "910.938 kg".
func TestComputeSIOutsidePrefixTable(t *testing.T) {
	tests := []struct {
		name string
		in   float64
		want float64
		pfx  string
	}{
		{"electron mass", 9.1093837015e-31, 0.91093837015, "q"},
		{"planck constant", 6.62607015e-34, 0.000662607015, "q"},
		{"below the table", 1e-33, 0.001, "q"},
		{"far below the table", 1e-45, 1e-15, "q"},
		{"above the table", 1e34, 10000, "Q"},
		{"far above the table", 1e60, 1e30, "Q"},
		{"largest float64", math.MaxFloat64, math.MaxFloat64 / 1e30, "Q"},
		{"negative below the table", -9.1093837015e-31, -0.91093837015, "q"},
		{"last exponent in the table", 1e-30, 1, "q"},
	}

	for _, test := range tests {
		got, pfx := ComputeSI(test.in)
		if pfx != test.pfx {
			t.Errorf("%s: ComputeSI(%g) prefix = %q, want %q", test.name, test.in, pfx, test.pfx)
		}
		if rel := math.Abs(got/test.want - 1); rel > 1e-9 {
			t.Errorf("%s: ComputeSI(%g) value = %g, want %g", test.name, test.in, got, test.want)
		}
	}
}

// The property the bug broke: whatever prefix comes back, multiplying the
// value by that prefix's power of ten has to give the input again. This is
// what callers rely on and what makes SI/ParseSI a round trip.
func TestComputeSIPreservesMagnitude(t *testing.T) {
	for exp := -320; exp <= 308; exp++ {
		in := math.Pow(10, float64(exp))
		if in == 0 || math.IsInf(in, 0) {
			continue
		}
		value, prefix := ComputeSI(in)
		mult, ok := revSIPrefixTable[prefix]
		if !ok {
			t.Fatalf("1e%d: ComputeSI returned prefix %q, which is not in the table", exp, prefix)
		}
		if rel := math.Abs(value*mult/in - 1); rel > 1e-9 {
			t.Errorf("1e%d: ComputeSI = (%g, %q); %g * %g = %g, want %g",
				exp, value, prefix, value, mult, value*mult, in)
		}
	}
}

// Infinities and NaN have no magnitude a prefix can name. Clamping the
// exponent to the table must not pin them to its last entry, or SI prints
// +Inf as "+Inf Qx", as if it were a finite number scaled by 10^30.
func TestComputeSINonFinite(t *testing.T) {
	tests := []struct {
		name string
		in   float64
		si   string
		siwd string
	}{
		{"+Inf", math.Inf(1), "+Inf x", "+Inf x"},
		{"-Inf", math.Inf(-1), "-Inf x", "-Inf x"},
		{"NaN", math.NaN(), "NaN x", "NaN x"},
	}

	for _, test := range tests {
		value, prefix := ComputeSI(test.in)
		if prefix != "" {
			t.Errorf("%s: ComputeSI prefix = %q, want \"\"", test.name, prefix)
		}
		if math.IsNaN(test.in) {
			if !math.IsNaN(value) {
				t.Errorf("%s: ComputeSI value = %g, want NaN", test.name, value)
			}
		} else if value != test.in {
			t.Errorf("%s: ComputeSI value = %g, want %g", test.name, value, test.in)
		}
		if got := SI(test.in, "x"); got != test.si {
			t.Errorf("%s: SI = %q, want %q", test.name, got, test.si)
		}
		if got := SIWithDigits(test.in, 2, "x"); got != test.siwd {
			t.Errorf("%s: SIWithDigits = %q, want %q", test.name, got, test.siwd)
		}
	}
}

func TestSIWithFixedDigits(t *testing.T) {
	for _, tc := range []struct {
		name     string
		value    float64
		decimals int
		want     string
	}{
		{"whole", 1e6, 2, "1.00 MB"},
		{"fraction", 1250, 3, "1.250 kB"},
		{"matches SIWithDigits truncation", 1299, 2, "1.29 kB"},
		{"negative micro", -1.25e-6, 2, "-1.25 µB"},
		{"zero places", 1250, 0, "1 kB"},
		{"negative places", 1250, -1, "1 kB"},
		{"six-place ceiling", 1250, 100, "1.250000 kB"},
		{"zero", 0, 2, "0.00 B"},
		{"nan", math.NaN(), 2, "NaN B"},
		{"infinity", math.Inf(1), 2, "+Inf B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := SIWithFixedDigits(tc.value, tc.decimals, "B"); got != tc.want {
				t.Errorf("SIWithFixedDigits(%v, %d, B) = %q, want %q", tc.value, tc.decimals, got, tc.want)
			}
		})
	}

	if got := SIWithDigits(1250, 3, "B"); got != "1.25 kB" {
		t.Errorf("SIWithDigits(1250, 3, B) = %q, want 1.25 kB", got)
	}
}
