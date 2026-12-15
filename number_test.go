package humanize

import (
	"math"
	"testing"
)

type TestStruct struct {
	name      string
	format    string
	num       float64
	formatted string
}

func TestFormatFloat(t *testing.T) {
	tests := []TestStruct{
		{"default", "", 12345.6789, "12,345.68"},
		{"#", "#", 12345.6789, "12345.678900000"},
		{"#.", "#.", 12345.6789, "12346"},
		{"#,#", "#,#", 12345.6789, "12345,7"},
		{"#,##", "#,##", 12345.6789, "12345,68"},
		{"#,###", "#,###", 12345.6789, "12345,679"},
		{"#,###.", "#,###.", 12345.6789, "12,346"},
		{"#,###.##", "#,###.##", 12345.6789, "12,345.68"},
		{"#,###.###", "#,###.###", 12345.6789, "12,345.679"},
		{"#,###.####", "#,###.####", 12345.6789, "12,345.6789"},
		{"#.###,######", "#.###,######", 12345.6789, "12.345,678900"},
		{"bug46", "#,###.##", 52746220055.92342, "52,746,220,055.92"},
		{"int64 boundary", "#,###.##", 9223372036854775808, "9,223,372,036,854,775,808.00"},
		{"negative int64 boundary", "#,###.##", -9223372036854775808, "-9,223,372,036,854,775,808.00"},
		{"large integer", "#.", 1e20, "100000000000000000000"},
		{"large integer with sign", "+#.###,##", 1e20, "+100.000.000.000.000.000.000,00"},
		{"carry into the last digit", "#,###.#", 8894.75, "8,894.8"},
		{"carry into the last digit, negative", "#,###.#", -8894.75, "-8,894.8"},
		{"just above a tie", "#,###.##", 71.575, "71.58"},
		{"exact tie rounds up", "#,###.##", 945.125, "945.13"},
		{"exact tie rounds up, small", "#,###.##", 0.125, "0.13"},
		{"exact tie rounds up, large", "#,###.#", 731701778190334.75, "731,701,778,190,334.8"},
		{"just below a tie", "#,###.##", 1.005, "1.00"},
		{"#\u202f###,##", "#\u202f###,##", 12345.6789, "12 345,68"},

		// special cases
		{"NaN", "#", math.NaN(), "NaN"},
		{"+Inf", "#", math.Inf(1), "Infinity"},
		{"-Inf", "#", math.Inf(-1), "-Infinity"},
		{"signStr <= -0.000000001", "", -0.000000002, "-0.00"},
		{"signStr = 0", "", 0, "0.00"},
		{"Format directive must start with +", "+000", 12345.6789, "+12345.678900000"},
	}

	for _, test := range tests {
		got := FormatFloat(test.format, test.num)
		if got != test.formatted {
			t.Errorf("On %v (%v, %v), got %v, wanted %v",
				test.name, test.format, test.num, got, test.formatted)
		}
	}
	// Test a single integer
	got := FormatInteger("#", 12345)
	if got != "12345.000000000" {
		t.Errorf("On %v (%v, %v), got %v, wanted %v",
			"integerTest", "#", 12345, got, "12345.000000000")
	}
	// Test the things that could panic
	panictests := []TestStruct{
		{"FormatFloat(): invalid positive sign directive", "-", 12345.6789, "12,345.68"},
		{"FormatFloat(): thousands separator directive must be followed by 3 digit-specifiers", "0.01", 12345.6789, "12,345.68"},
	}
	for _, test := range panictests {
		didPanic := false
		var message interface{}
		func() {

			defer func() {
				if message = recover(); message != nil {
					didPanic = true
				}
			}()

			// call the target function
			_ = FormatFloat(test.format, test.num)

		}()
		if didPanic != true {
			t.Errorf("On %v, should have panic and did not.",
				test.name)
		}
	}

}

// FormatFloat documents 9 as the highest allowed precision, but a format
// asking for more decimal places indexed past the 10-entry rounding
// tables and panicked. It must honor the documented cap instead.
func TestFormatFloatPrecisionAboveNine(t *testing.T) {
	tests := []TestStruct{
		{"10 decimals", "#.##########", 1.5, "1.500000000"},
		{"12 decimals", "#.############", 12345.6789, "12345.678900000"},
		{"10 decimals with thousands separator", "#,###.##########", 12345.6789, "12,345.678900000"},
		{"10 decimals rounding carry", "#.##########", 1.9999999999, "2.000000000"},
		{"9 decimals unchanged", "#.#########", 1.5, "1.500000000"},
	}

	for _, test := range tests {
		got := FormatFloat(test.format, test.num)
		if got != test.formatted {
			t.Errorf("On %v (%v, %v), got %v, wanted %v",
				test.name, test.format, test.num, got, test.formatted)
		}
	}
}
